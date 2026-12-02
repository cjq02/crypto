package service

import (
	"crypto-api/internal/errors"
	"crypto-api/internal/model"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

type klineCacheEntry struct {
	data   []model.KlinePoint
	expiry time.Time
}

type MarketPriceService struct {
	client       *http.Client
	baseURL      string
	baseURLs     []string
	provider     string
	rdb          *redis.Client
	klineCache   map[string]*klineCacheEntry
	klineCacheMu sync.Mutex
}

func (s *MarketPriceService) SetRedisClient(rdb *redis.Client) {
	s.rdb = rdb
}

func (s *MarketPriceService) cleanKlineCache() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.klineCacheMu.Lock()
		now := time.Now()
		for k, v := range s.klineCache {
			if now.After(v.expiry) {
				delete(s.klineCache, k)
			}
		}
		s.klineCacheMu.Unlock()
	}
}

type binanceTickerPriceResponse struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

type okxTickerResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data []struct {
		InstID string `json:"instId"`
		Last   string `json:"last"`
	} `json:"data"`
}

type gateTickerResponse []struct {
	CurrencyPair string `json:"currency_pair"`
	Last         string `json:"last"`
}

func NewMarketPriceService() *MarketPriceService {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("CRYPTO_PRICE_PROVIDER")))
	if provider == "" {
		provider = "gate"
	}

	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("CRYPTO_PRICE_BASE_URL")), "/")
	var baseURLs []string
	if baseURL == "" {
		switch provider {
		case "binance":
			baseURL = "https://api.binance.com"
			baseURLs = []string{baseURL}
		case "gate", "gateio":
			provider = "gate"
			baseURL = "https://api.gateio.ws"
			baseURLs = []string{baseURL}
		default:
			baseURL = "https://app.okx.com"
			baseURLs = []string{"https://app.okx.com", "https://www.okx.com"}
		}
	} else {
		baseURLs = []string{baseURL}
	}

	svc := &MarketPriceService{
		client:     &http.Client{Timeout: 5 * time.Second},
		baseURL:    baseURL,
		baseURLs:   baseURLs,
		provider:   provider,
		klineCache: make(map[string]*klineCacheEntry),
	}
	go svc.cleanKlineCache()
	return svc
}

func (s *MarketPriceService) ProviderName() string {
	return s.provider
}

func normalizeAssetSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}

func normalizeBaseCurrency(baseCurrency string) string {
	normalized := strings.ToUpper(strings.TrimSpace(baseCurrency))
	if normalized == "" {
		return "USDT"
	}
	return normalized
}

func buildTradingPair(symbol string, baseCurrency string) string {
	normalizedSymbol := normalizeAssetSymbol(symbol)
	normalizedBaseCurrency := normalizeBaseCurrency(baseCurrency)
	if normalizedSymbol == "" {
		return ""
	}
	return normalizedSymbol + normalizedBaseCurrency
}

func (s *MarketPriceService) GetLatestPrice(symbol string, baseCurrency string) (string, float64, error) {
	tradingPair := buildTradingPair(symbol, baseCurrency)
	if tradingPair == "" {
		return "", 0, errors.NewValidationError("币种不能为空")
	}

	switch s.provider {
	case "binance":
		return s.getBinanceLatestPrice(symbol, baseCurrency)
	case "gate":
		return s.getGateLatestPrice(symbol, baseCurrency)
	case "okx":
		return s.getOKXLatestPrice(symbol, baseCurrency)
	default:
		return "", 0, errors.NewValidationError("不支持的行情源: " + s.provider)
	}
}

func (s *MarketPriceService) getBinanceLatestPrice(symbol string, baseCurrency string) (string, float64, error) {
	tradingPair := buildTradingPair(symbol, baseCurrency)
	if tradingPair == "" {
		return "", 0, errors.NewValidationError("币种不能为空")
	}

	endpoint := fmt.Sprintf("%s/api/v3/ticker/price?symbol=%s", s.baseURL, url.QueryEscape(tradingPair))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return tradingPair, 0, errors.NewInternalError("行情请求创建失败", err)
	}
	req.Header.Set("User-Agent", "cjq-keeper/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return tradingPair, 0, errors.NewInternalError("行情请求失败", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return tradingPair, 0, errors.NewInternalError("行情服务返回错误", fmt.Errorf("status=%d", resp.StatusCode))
	}

	var payload binanceTickerPriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return tradingPair, 0, errors.NewInternalError("行情响应解析失败", err)
	}

	var price float64
	if _, err := fmt.Sscanf(payload.Price, "%f", &price); err != nil {
		return tradingPair, 0, errors.NewInternalError("行情价格解析失败", err)
	}
	return tradingPair, price, nil
}

func (s *MarketPriceService) getOKXLatestPrice(symbol string, baseCurrency string) (string, float64, error) {
	normalizedSymbol := normalizeAssetSymbol(symbol)
	normalizedBaseCurrency := normalizeBaseCurrency(baseCurrency)
	if normalizedSymbol == "" {
		return "", 0, errors.NewValidationError("币种不能为空")
	}

	tradingPair := buildTradingPair(normalizedSymbol, normalizedBaseCurrency)
	instID := fmt.Sprintf("%s-%s", normalizedSymbol, normalizedBaseCurrency)
	var lastErr error
	for _, candidateBaseURL := range s.baseURLs {
		endpoint := fmt.Sprintf("%s/api/v5/market/ticker?instId=%s", strings.TrimRight(candidateBaseURL, "/"), url.QueryEscape(instID))
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return tradingPair, 0, errors.NewInternalError("行情请求创建失败", err)
		}
		req.Header.Set("User-Agent", "cjq-keeper/1.0")

		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		var payload okxTickerResponse
		decodeErr := func() error {
			defer resp.Body.Close()
			if resp.StatusCode >= http.StatusBadRequest {
				return fmt.Errorf("status=%d", resp.StatusCode)
			}
			if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
				return err
			}
			if payload.Code != "0" {
				return fmt.Errorf("code=%s msg=%s", payload.Code, payload.Msg)
			}
			if len(payload.Data) == 0 {
				return fmt.Errorf("instId=%s empty data", instID)
			}
			return nil
		}()
		if decodeErr != nil {
			lastErr = decodeErr
			continue
		}

		price, err := strconv.ParseFloat(payload.Data[0].Last, 64)
		if err != nil {
			return tradingPair, 0, errors.NewInternalError("行情价格解析失败", err)
		}
		return tradingPair, price, nil
	}

	return tradingPair, 0, errors.NewInternalError("行情请求失败", lastErr)
}

func (s *MarketPriceService) getGateLatestPrice(symbol string, baseCurrency string) (string, float64, error) {
	tradingPair := buildTradingPair(symbol, baseCurrency)
	if tradingPair == "" {
		return "", 0, errors.NewValidationError("币种不能为空")
	}
	currencyPair := fmt.Sprintf("%s_%s", normalizeAssetSymbol(symbol), normalizeBaseCurrency(baseCurrency))
	endpoint := fmt.Sprintf("%s/api/v4/spot/tickers?currency_pair=%s", s.baseURL, url.QueryEscape(currencyPair))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return tradingPair, 0, errors.NewInternalError("行情请求创建失败", err)
	}
	req.Header.Set("User-Agent", "cjq-keeper/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return tradingPair, 0, errors.NewInternalError("行情请求失败", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return tradingPair, 0, errors.NewInternalError("行情服务返回错误", fmt.Errorf("status=%d", resp.StatusCode))
	}

	var payload gateTickerResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return tradingPair, 0, errors.NewInternalError("行情响应解析失败", err)
	}
	if len(payload) == 0 {
		return tradingPair, 0, errors.NewInternalError("行情响应为空", fmt.Errorf("currency_pair=%s", currencyPair))
	}

	price, err := strconv.ParseFloat(payload[0].Last, 64)
	if err != nil {
		return tradingPair, 0, errors.NewInternalError("行情价格解析失败", err)
	}
	return tradingPair, price, nil
}

func klineCacheTTL(interval string) time.Duration {
	switch interval {
	case "1m":
		return 3 * time.Second
	case "5m":
		return 8 * time.Second
	case "15m":
		return 15 * time.Second
	case "30m":
		return 30 * time.Second
	default:
		return 60 * time.Second
	}
}

func (s *MarketPriceService) GetKlines(symbol, baseCurrency, interval string, limit int) ([]model.KlinePoint, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	cacheKey := fmt.Sprintf("cjq:kline:%s:%s:%s:%d", symbol, baseCurrency, interval, limit)
	ttl := klineCacheTTL(interval)
	ctx := context.Background()

	if s.rdb != nil {
		if data, err := s.rdb.Get(ctx, cacheKey).Result(); err == nil {
			var klines []model.KlinePoint
			if json.Unmarshal([]byte(data), &klines) == nil {
				return klines, nil
			}
		}
	} else {
		s.klineCacheMu.Lock()
		if entry, ok := s.klineCache[cacheKey]; ok && time.Now().Before(entry.expiry) {
			s.klineCacheMu.Unlock()
			return entry.data, nil
		}
		s.klineCacheMu.Unlock()
	}

	var klines []model.KlinePoint
	var err error
	switch s.provider {
	case "binance":
		klines, err = s.getBinanceKlines(symbol, baseCurrency, interval, limit)
	case "gate":
		klines, err = s.getGateKlines(symbol, baseCurrency, interval, limit)
	case "okx":
		klines, err = s.getOKXKlines(symbol, baseCurrency, interval, limit)
	default:
		return nil, errors.NewValidationError("不支持的行情源: " + s.provider)
	}

	if err != nil {
		return nil, err
	}

	if s.rdb != nil {
		if data, err := json.Marshal(klines); err == nil {
			s.rdb.SetEX(ctx, cacheKey, data, ttl)
		}
	} else {
		s.klineCacheMu.Lock()
		s.klineCache[cacheKey] = &klineCacheEntry{
			data:   klines,
			expiry: time.Now().Add(ttl),
		}
		s.klineCacheMu.Unlock()
	}

	return klines, nil
}

type binanceKlineResponse [][]interface{}

func (s *MarketPriceService) getBinanceKlines(symbol, baseCurrency, interval string, limit int) ([]model.KlinePoint, error) {
	tradingPair := buildTradingPair(symbol, baseCurrency)
	if tradingPair == "" {
		return nil, errors.NewValidationError("币种不能为空")
	}
	interval = mapKlineInterval(interval)
	endpoint := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&limit=%d", s.baseURL, url.QueryEscape(tradingPair), interval, limit)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.NewInternalError("K线请求创建失败", err)
	}
	req.Header.Set("User-Agent", "cjq-keeper/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, errors.NewInternalError("K线请求失败", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, errors.NewInternalError("K线服务返回错误", fmt.Errorf("status=%d", resp.StatusCode))
	}

	var payload binanceKlineResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, errors.NewInternalError("K线响应解析失败", err)
	}

	klines := make([]model.KlinePoint, 0, len(payload))
	for _, k := range payload {
		if len(k) < 6 {
			continue
		}
		var ts int64
		if f, ok := k[0].(float64); ok {
			ts = int64(f)
		}
		var open, high, low, close_, volume float64
		if f, ok := k[1].(float64); ok { open = f }
		if f, ok := k[2].(float64); ok { high = f }
		if f, ok := k[3].(float64); ok { low = f }
		if f, ok := k[4].(float64); ok { close_ = f }
		if f, ok := k[5].(float64); ok { volume = f }
		klines = append(klines, model.KlinePoint{
			Timestamp: ts,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close_,
			Volume:    volume,
		})
	}
	return klines, nil
}

type okxKlineResponse struct {
	Code string     `json:"code"`
	Msg  string     `json:"msg"`
	Data [][]string `json:"data"`
}

func (s *MarketPriceService) getOKXKlines(symbol, baseCurrency, interval string, limit int) ([]model.KlinePoint, error) {
	normalizedSymbol := normalizeAssetSymbol(symbol)
	normalizedBaseCurrency := normalizeBaseCurrency(baseCurrency)
	if normalizedSymbol == "" {
		return nil, errors.NewValidationError("币种不能为空")
	}

	instID := fmt.Sprintf("%s-%s", normalizedSymbol, normalizedBaseCurrency)
	bar := mapOKXKlineInterval(interval)
	var lastErr error

	for _, candidateBaseURL := range s.baseURLs {
		endpoint := fmt.Sprintf("%s/api/v5/market/candles?instId=%s&bar=%s&limit=%d",
			strings.TrimRight(candidateBaseURL, "/"), url.QueryEscape(instID), bar, limit)
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			lastErr = errors.NewInternalError("K线请求创建失败", err)
			continue
		}
		req.Header.Set("User-Agent", "cjq-keeper/1.0")

		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = errors.NewInternalError("K线请求失败", err)
			continue
		}

		var payload okxKlineResponse
		decodeErr := func() error {
			defer resp.Body.Close()
			if resp.StatusCode >= http.StatusBadRequest {
				return fmt.Errorf("status=%d", resp.StatusCode)
			}
			if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
				return err
			}
			if payload.Code != "0" {
				return fmt.Errorf("code=%s msg=%s", payload.Code, payload.Msg)
			}
			if len(payload.Data) == 0 {
				return fmt.Errorf("instId=%s empty data", instID)
			}
			return nil
		}()
		if decodeErr != nil {
			lastErr = errors.NewInternalError("K线响应解析失败", decodeErr)
			continue
		}

		klines := make([]model.KlinePoint, 0, len(payload.Data))
		for _, k := range payload.Data {
			if len(k) < 6 {
				continue
			}
			ts, _ := strconv.ParseInt(k[0], 10, 64)
			open, _ := strconv.ParseFloat(k[1], 64)
			high, _ := strconv.ParseFloat(k[2], 64)
			low, _ := strconv.ParseFloat(k[3], 64)
			close_, _ := strconv.ParseFloat(k[4], 64)
			volume, _ := strconv.ParseFloat(k[5], 64)
			klines = append(klines, model.KlinePoint{
				Timestamp: ts,
				Open:      open,
				High:      high,
				Low:       low,
				Close:     close_,
				Volume:    volume,
			})
		}
		return klines, nil
	}

	return nil, lastErr
}

func (s *MarketPriceService) getGateKlines(symbol, baseCurrency, interval string, limit int) ([]model.KlinePoint, error) {
	currencyPair := fmt.Sprintf("%s_%s", normalizeAssetSymbol(symbol), normalizeBaseCurrency(baseCurrency))
	interval = mapKlineInterval(interval)

	endpoint := fmt.Sprintf("%s/api/v4/spot/candlesticks?currency_pair=%s&interval=%s&limit=%d",
		s.baseURL, url.QueryEscape(currencyPair), interval, limit)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.NewInternalError("K线请求创建失败", err)
	}
	req.Header.Set("User-Agent", "cjq-keeper/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, errors.NewInternalError("K线请求失败", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, errors.NewInternalError("K线服务返回错误", fmt.Errorf("status=%d", resp.StatusCode))
	}

	var payload [][]string
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, errors.NewInternalError("K线响应解析失败", err)
	}

	klines := make([]model.KlinePoint, 0, len(payload))
	for _, k := range payload {
		if len(k) < 6 {
			continue
		}
		ts, _ := strconv.ParseInt(k[0], 10, 64)
		volume, _ := strconv.ParseFloat(k[1], 64)
		close_, _ := strconv.ParseFloat(k[2], 64)
		high, _ := strconv.ParseFloat(k[3], 64)
		low, _ := strconv.ParseFloat(k[4], 64)
		open, _ := strconv.ParseFloat(k[5], 64)
		klines = append(klines, model.KlinePoint{
			Timestamp: ts * 1000,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     close_,
			Volume:    volume,
		})
	}
	return klines, nil
}

func mapKlineInterval(interval string) string {
	switch interval {
	case "1m", "5m", "15m", "30m":
		return interval
	case "1h", "1H", "2h", "2H", "4h", "4H", "6h", "6H", "8h", "8H", "12h", "12H":
		return strings.ToLower(interval)
	case "1d", "1D", "1w", "1W":
		return strings.ToLower(interval)
	default:
		return "5m"
	}
}

func mapOKXKlineInterval(interval string) string {
	switch interval {
	case "1m":
		return "1m"
	case "5m":
		return "5m"
	case "15m":
		return "15m"
	case "30m":
		return "30m"
	case "1h", "1H":
		return "1H"
	case "2h", "2H":
		return "2H"
	case "4h", "4H":
		return "4H"
	case "6h", "6H":
		return "6H"
	case "8h", "8H":
		return "8H"
	case "12h", "12H":
		return "12H"
	case "1d", "1D":
		return "1D"
	default:
		return "5m"
	}
}
