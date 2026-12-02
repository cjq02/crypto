package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

type PriceSnapshot struct {
	Timestamp time.Time
	Price     float64
}

type PriceSnapshotStore struct {
	mu        sync.RWMutex
	data      map[string][]PriceSnapshot
	maxWindow time.Duration
	rdb       *redis.Client
	prefix    string
}

func NewPriceSnapshotStore(maxWindowMinutes int, rdb *redis.Client) *PriceSnapshotStore {
	s := &PriceSnapshotStore{
		data:      make(map[string][]PriceSnapshot),
		maxWindow: time.Duration(maxWindowMinutes) * time.Minute,
		rdb:       rdb,
		prefix:    "crypto:price:",
	}
	if rdb != nil {
		go s.redisCleanLoop()
	}
	return s
}

func key(symbol, baseCurrency string) string {
	return fmt.Sprintf("%s/%s", symbol, baseCurrency)
}

func (s *PriceSnapshotStore) redisKey(symbol, baseCurrency string) string {
	return s.prefix + key(symbol, baseCurrency)
}

func (s *PriceSnapshotStore) Push(symbol, baseCurrency string, price float64) {
	now := time.Now()
	if s.rdb != nil {
		s.pushRedis(symbol, baseCurrency, price, now)
		return
	}
	s.pushMemory(symbol, baseCurrency, price, now)
}

func (s *PriceSnapshotStore) pushRedis(symbol, baseCurrency string, price float64, now time.Time) {
	k := s.redisKey(symbol, baseCurrency)
	member := fmt.Sprintf("%d:%f", now.UnixNano(), price)
	ctx := context.Background()
	pipe := s.rdb.Pipeline()
	pipe.ZAdd(ctx, k, &redis.Z{Score: float64(now.UnixNano()), Member: member})
	cutoff := float64(now.Add(-s.maxWindow).UnixNano())
	pipe.ZRemRangeByScore(ctx, k, "0", fmt.Sprintf("%.0f", cutoff))
	if _, err := pipe.Exec(ctx); err != nil {
		log.Printf("crypto price snapshot redis push error: %v", err)
	}
}

func (s *PriceSnapshotStore) pushMemory(symbol, baseCurrency string, price float64, now time.Time) {
	k := key(symbol, baseCurrency)
	cutoff := now.Add(-s.maxWindow)

	s.mu.Lock()
	entries := s.data[k]
	i := 0
	for ; i < len(entries) && entries[i].Timestamp.Before(cutoff); i++ {
	}
	if i > 0 {
		entries = entries[i:]
	}
	entries = append(entries, PriceSnapshot{Timestamp: now, Price: price})
	s.data[k] = entries
	s.mu.Unlock()
}

// GetMovementPctInWindow 返回窗口内最高-最低价的涨跌幅百分比（反映真实最大波动）
// 同时返回最新价、最早价、最低价、最高价用于方向判断
func (s *PriceSnapshotStore) GetMovementPctInWindow(symbol, baseCurrency string, windowMinutes int) (pctChange float64, latestPrice float64, earliestPrice float64, minPrice float64, maxPrice float64, ok bool) {
	if s.rdb != nil {
		return s.getMovementPctRedis(symbol, baseCurrency, windowMinutes)
	}
	return s.getMovementPctMemory(symbol, baseCurrency, windowMinutes)
}

func (s *PriceSnapshotStore) getMovementPctRedis(symbol, baseCurrency string, windowMinutes int) (float64, float64, float64, float64, float64, bool) {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	window := time.Duration(windowMinutes) * time.Minute
	cutoff := time.Now().Add(-window)

	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min: fmt.Sprintf("%.0f", float64(cutoff.UnixNano())),
		Max: "+inf",
	}).Result()
	if err != nil || len(entries) < 2 {
		return 0, 0, 0, 0, 0, false
	}

	// 遍历窗口内所有价格，找出最低和最高、最新和最早
	latestPrice := parseMemberPrice(entries[0].Member)
	earliestPrice := parseMemberPrice(entries[len(entries)-1].Member)
	minPrice := latestPrice
	maxPrice := latestPrice
	for _, entry := range entries {
		p := parseMemberPrice(entry.Member)
		if p < minPrice {
			minPrice = p
		}
		if p > maxPrice {
			maxPrice = p
		}
	}

	if earliestPrice == 0 {
		return 0, 0, 0, 0, 0, false
	}

	// 从最低点算最大波动百分比 (max-min)/min * 100
	pctChange := (maxPrice - minPrice) / minPrice * 100
	pctChange = math.Round(pctChange*10) / 10
	return pctChange, latestPrice, earliestPrice, minPrice, maxPrice, true
}

func (s *PriceSnapshotStore) getMovementPctMemory(symbol, baseCurrency string, windowMinutes int) (float64, float64, float64, float64, float64, bool) {
	k := key(symbol, baseCurrency)
	window := time.Duration(windowMinutes) * time.Minute
	cutoff := time.Now().Add(-window)

	s.mu.RLock()
	defer s.mu.RUnlock()

	entries := s.data[k]
	if len(entries) < 2 {
		return 0, 0, 0, 0, 0, false
	}
	start := -1
	for i, entry := range entries {
		if !entry.Timestamp.Before(cutoff) {
			start = i
			break
		}
	}
	if start == -1 || start >= len(entries)-1 {
		return 0, 0, 0, 0, 0, false
	}

	// 在窗口范围内找出最低价和最高价
	windowEntries := entries[start:]
	minPrice := windowEntries[0].Price
	maxPrice := windowEntries[0].Price
	for _, entry := range windowEntries {
		if entry.Price < minPrice {
			minPrice = entry.Price
		}
		if entry.Price > maxPrice {
			maxPrice = entry.Price
		}
	}
	latestPrice := windowEntries[len(windowEntries)-1].Price
	earliestPrice := windowEntries[0].Price

	if earliestPrice == 0 {
		return 0, 0, 0, 0, 0, false
	}

	// 从最低点算最大波动百分比 (max-min)/min * 100
	pctChange := (maxPrice - minPrice) / minPrice * 100
	pctChange = math.Round(pctChange*10) / 10
	return pctChange, latestPrice, earliestPrice, minPrice, maxPrice, true
}

func (s *PriceSnapshotStore) GetChangeInWindow(symbol, baseCurrency string, windowMinutes int) (pctChange float64, earliestPrice float64, ok bool) {
	if s.rdb != nil {
		return s.getChangeRedis(symbol, baseCurrency, windowMinutes)
	}
	return s.getChangeMemory(symbol, baseCurrency, windowMinutes)
}

func parseMemberPrice(member interface{}) float64 {
	s := fmt.Sprintf("%v", member)
	parts := strings.Split(s, ":")
	if len(parts) == 2 {
		p, err := strconv.ParseFloat(parts[1], 64)
		if err == nil {
			return p
		}
	}
	return 0
}

func (s *PriceSnapshotStore) getChangeRedis(symbol, baseCurrency string, windowMinutes int) (float64, float64, bool) {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	window := time.Duration(windowMinutes) * time.Minute
	cutoff := time.Now().Add(-window)

	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min: fmt.Sprintf("%.0f", float64(cutoff.UnixNano())),
		Max: "+inf",
	}).Result()
	if err != nil || len(entries) < 2 {
		return 0, 0, false
	}

	latestPrice := parseMemberPrice(entries[0].Member)
	earliestPrice := parseMemberPrice(entries[len(entries)-1].Member)
	if earliestPrice == 0 {
		return 0, 0, false
	}

	pctChange := (latestPrice - earliestPrice) / earliestPrice * 100
	return math.Round(pctChange*10) / 10, earliestPrice, true
}

func (s *PriceSnapshotStore) getChangeMemory(symbol, baseCurrency string, windowMinutes int) (float64, float64, bool) {
	k := key(symbol, baseCurrency)
	window := time.Duration(windowMinutes) * time.Minute
	cutoff := time.Now().Add(-window)

	s.mu.RLock()
	entries := s.data[k]
	if len(entries) < 2 {
		s.mu.RUnlock()
		return 0, 0, false
	}
	earliest := -1
	for i, entry := range entries {
		if !entry.Timestamp.Before(cutoff) {
			earliest = i
			break
		}
	}
	if earliest == -1 || earliest >= len(entries)-1 {
		s.mu.RUnlock()
		return 0, 0, false
	}
	earliestPrice := entries[earliest].Price
	latestPrice := entries[len(entries)-1].Price
	s.mu.RUnlock()

	if earliestPrice == 0 {
		return 0, 0, false
	}
	pctChange := (latestPrice - earliestPrice) / earliestPrice * 100
	return math.Round(pctChange*10) / 10, earliestPrice, true
}

var defaultChangeWindows = []int{5, 15, 30, 60}

func (s *PriceSnapshotStore) GetChangesForWindows(symbol, baseCurrency string) []PriceChange {
	windows := defaultChangeWindows
	result := make([]PriceChange, 0, len(windows))
	for _, wm := range windows {
		pct, _, ok := s.GetChangeInWindow(symbol, baseCurrency, wm)
		if !ok {
			continue
		}
		result = append(result, PriceChange{WindowMinutes: wm, Pct: pct})
	}
	return result
}

func (s *PriceSnapshotStore) getRecentPrices(symbol, baseCurrency string, limit int) []float64 {
	if s.rdb != nil {
		return s.getRecentPricesRedis(symbol, baseCurrency, limit)
	}
	return s.getRecentPricesMemory(symbol, baseCurrency, limit)
}

func (s *PriceSnapshotStore) getRecentPricesRedis(symbol, baseCurrency string, limit int) []float64 {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   "+inf",
		Count: int64(limit + 10),
	}).Result()
	if err != nil || len(entries) == 0 {
		return nil
	}
	prices := make([]float64, min(limit, len(entries)))
	for i := 0; i < len(prices); i++ {
		prices[i] = parseMemberPrice(entries[i].Member)
	}
	reverseSlice(prices)
	return prices
}

func (s *PriceSnapshotStore) getRecentPricesMemory(symbol, baseCurrency string, limit int) []float64 {
	k := key(symbol, baseCurrency)
	s.mu.RLock()
	entries := s.data[k]
	if len(entries) == 0 {
		s.mu.RUnlock()
		return nil
	}
	prices := make([]float64, min(limit, len(entries)))
	start := len(entries) - min(limit, len(entries))
	for i := 0; i < len(prices); i++ {
		prices[i] = entries[start+i].Price
	}
	s.mu.RUnlock()
	return prices
}

func (s *PriceSnapshotStore) ConsecutiveUp(symbol, baseCurrency string, periods int) bool {
	prices := s.getRecentPrices(symbol, baseCurrency, periods+1)
	if len(prices) < periods+1 {
		return false
	}
	for i := 1; i < len(prices); i++ {
		if prices[i] <= prices[i-1] {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) ConsecutiveDown(symbol, baseCurrency string, periods int) bool {
	prices := s.getRecentPrices(symbol, baseCurrency, periods+1)
	if len(prices) < periods+1 {
		return false
	}
	for i := 1; i < len(prices); i++ {
		if prices[i] >= prices[i-1] {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) Bounce(symbol, baseCurrency string, downPeriods, upPeriods int) bool {
	prices := s.getRecentPrices(symbol, baseCurrency, downPeriods+upPeriods+1)
	if len(prices) < downPeriods+upPeriods+1 {
		return false
	}
	mid := downPeriods
	for i := 1; i <= mid; i++ {
		if prices[i] >= prices[i-1] {
			return false
		}
	}
	for i := mid + 1; i < len(prices); i++ {
		if prices[i] <= prices[i-1] {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) PeakDrop(symbol, baseCurrency string, upPeriods, downPeriods int) bool {
	prices := s.getRecentPrices(symbol, baseCurrency, downPeriods+upPeriods+1)
	if len(prices) < downPeriods+upPeriods+1 {
		return false
	}
	mid := upPeriods
	for i := 1; i <= mid; i++ {
		if prices[i] <= prices[i-1] {
			return false
		}
	}
	for i := mid + 1; i < len(prices); i++ {
		if prices[i] >= prices[i-1] {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) NewHigh(symbol, baseCurrency string, hours int) bool {
	if s.rdb != nil {
		return s.newHighRedis(symbol, baseCurrency, hours)
	}
	return s.newHighMemory(symbol, baseCurrency, hours)
}

func (s *PriceSnapshotStore) NewLow(symbol, baseCurrency string, hours int) bool {
	if s.rdb != nil {
		return s.newLowRedis(symbol, baseCurrency, hours)
	}
	return s.newLowMemory(symbol, baseCurrency, hours)
}

func (s *PriceSnapshotStore) newHighRedis(symbol, baseCurrency string, hours int) bool {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)

	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min: fmt.Sprintf("%.0f", float64(cutoff.UnixNano())),
		Max: "+inf",
	}).Result()
	if err != nil || len(entries) < 2 {
		return false
	}
	latest := parseMemberPrice(entries[0].Member)
	if latest <= 0 {
		return false
	}
	for _, e := range entries[1:] {
		price := parseMemberPrice(e.Member)
		if price >= latest {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) newLowRedis(symbol, baseCurrency string, hours int) bool {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)

	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min: fmt.Sprintf("%.0f", float64(cutoff.UnixNano())),
		Max: "+inf",
	}).Result()
	if err != nil || len(entries) < 2 {
		return false
	}
	latest := parseMemberPrice(entries[0].Member)
	if latest <= 0 {
		return false
	}
	for _, e := range entries[1:] {
		price := parseMemberPrice(e.Member)
		if price <= latest {
			return false
		}
	}
	return true
}

func (s *PriceSnapshotStore) newHighMemory(symbol, baseCurrency string, hours int) bool {
	k := key(symbol, baseCurrency)
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)

	s.mu.RLock()
	entries := s.data[k]
	if len(entries) < 2 {
		s.mu.RUnlock()
		return false
	}
	latest := entries[len(entries)-1].Price
	for i := len(entries) - 2; i >= 0; i-- {
		if entries[i].Timestamp.Before(cutoff) {
			break
		}
		if entries[i].Price >= latest {
			s.mu.RUnlock()
			return false
		}
	}
	s.mu.RUnlock()
	return true
}

func (s *PriceSnapshotStore) newLowMemory(symbol, baseCurrency string, hours int) bool {
	k := key(symbol, baseCurrency)
	cutoff := time.Now().Add(-time.Duration(hours) * time.Hour)

	s.mu.RLock()
	entries := s.data[k]
	if len(entries) < 2 {
		s.mu.RUnlock()
		return false
	}
	latest := entries[len(entries)-1].Price
	for i := len(entries) - 2; i >= 0; i-- {
		if entries[i].Timestamp.Before(cutoff) {
			break
		}
		if entries[i].Price <= latest {
			s.mu.RUnlock()
			return false
		}
	}
	s.mu.RUnlock()
	return true
}

func reverseSlice(s []float64) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type PricePoint struct {
	Timestamp int64   `json:"timestamp"`
	Price     float64 `json:"price"`
}

func (s *PriceSnapshotStore) GetRecentPriceHistory(symbol, baseCurrency string, limit int) []PricePoint {
	if s.rdb != nil {
		return s.getRecentHistoryRedis(symbol, baseCurrency, limit)
	}
	return s.getRecentHistoryMemory(symbol, baseCurrency, limit)
}

func (s *PriceSnapshotStore) getRecentHistoryRedis(symbol, baseCurrency string, limit int) []PricePoint {
	k := s.redisKey(symbol, baseCurrency)
	ctx := context.Background()
	entries, err := s.rdb.ZRevRangeByScoreWithScores(ctx, k, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   "+inf",
		Count: int64(limit),
	}).Result()
	if err != nil || len(entries) == 0 {
		return nil
	}
	result := make([]PricePoint, 0, len(entries))
	for _, e := range entries {
		member := fmt.Sprintf("%v", e.Member)
		parts := strings.Split(member, ":")
		var p float64
		if len(parts) == 2 {
			p, _ = strconv.ParseFloat(parts[1], 64)
		}
		result = append(result, PricePoint{
			Timestamp: int64(e.Score),
			Price:     p,
		})
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

func (s *PriceSnapshotStore) getRecentHistoryMemory(symbol, baseCurrency string, limit int) []PricePoint {
	k := key(symbol, baseCurrency)
	s.mu.RLock()
	entries := s.data[k]
	if len(entries) == 0 {
		s.mu.RUnlock()
		return nil
	}
	n := min(limit, len(entries))
	result := make([]PricePoint, n)
	for i := 0; i < n; i++ {
		idx := len(entries) - n + i
		result[i] = PricePoint{
			Timestamp: entries[idx].Timestamp.UnixNano(),
			Price:     entries[idx].Price,
		}
	}
	s.mu.RUnlock()
	return result
}

func (s *PriceSnapshotStore) redisCleanLoop() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.cleanRedis()
	}
}

func (s *PriceSnapshotStore) cleanRedis() {
	ctx := context.Background()
	cutoff := float64(time.Now().Add(-s.maxWindow).UnixNano())
	iter := s.rdb.Scan(ctx, 0, s.prefix+"*", 100).Iterator()
	for iter.Next(ctx) {
		s.rdb.ZRemRangeByScore(ctx, iter.Val(), "0", fmt.Sprintf("%.0f", cutoff))
	}
	if err := iter.Err(); err != nil {
		log.Printf("crypto price snapshot clean error: %v", err)
	}
}

type PriceChange struct {
	WindowMinutes int     `json:"windowMinutes"`
	Pct           float64 `json:"pct"`
}

type StreakResult struct {
	Up   int
	Down int
}

func (s *PriceSnapshotStore) CurrentStreak(symbol, baseCurrency string) StreakResult {
	prices := s.getRecentPrices(symbol, baseCurrency, 11)
	if len(prices) < 2 {
		return StreakResult{}
	}
	up, down := 0, 0
	for i := 1; i < len(prices); i++ {
		if prices[i] > prices[i-1] {
			up++
		} else if prices[i] < prices[i-1] {
			down++
		}
	}
	return StreakResult{Up: up, Down: down}
}
