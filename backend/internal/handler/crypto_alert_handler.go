package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"crypto-api/internal/response"
	"crypto-api/internal/service"
)

type CryptoAlertHandler struct {
	cryptoAlertService *service.CryptoAlertService
	logger             *logger.Logger
}

func NewCryptoAlertHandler(cryptoAlertService *service.CryptoAlertService, appLogger *logger.Logger) *CryptoAlertHandler {
	return &CryptoAlertHandler{cryptoAlertService: cryptoAlertService, logger: appLogger}
}

func (h *CryptoAlertHandler) List(c *gin.Context) {
	userID, _ := c.Get("userID")
	alerts, err := h.cryptoAlertService.List(userID.(uint64))
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alerts)
}

func (h *CryptoAlertHandler) GroupedList(c *gin.Context) {
	userID, _ := c.Get("userID")
	groups, err := h.cryptoAlertService.ListGrouped(userID.(uint64))
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, groups)
}

func (h *CryptoAlertHandler) Create(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req model.CreateCryptoPriceAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	alert, err := h.cryptoAlertService.Create(userID.(uint64), &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alert)
}

func (h *CryptoAlertHandler) GetByID(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	alert, err := h.cryptoAlertService.GetByID(userID.(uint64), id)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alert)
}

func (h *CryptoAlertHandler) Update(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	var req model.UpdateCryptoPriceAlertRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	alert, err := h.cryptoAlertService.Update(userID.(uint64), id, &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alert)
}

func (h *CryptoAlertHandler) UpdateEnabled(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	var req model.UpdateCryptoPriceAlertEnabledRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	alert, err := h.cryptoAlertService.UpdateEnabled(userID.(uint64), id, req.IsEnabled)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alert)
}

func (h *CryptoAlertHandler) ResetStartFrom(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	alert, err := h.cryptoAlertService.ResetStartFrom(userID.(uint64), id)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, alert)
}

func (h *CryptoAlertHandler) Delete(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	if err := h.cryptoAlertService.Delete(userID.(uint64), id); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *CryptoAlertHandler) ListLogs(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	logs, err := h.cryptoAlertService.ListLogs(userID.(uint64), id)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, logs)
}

func (h *CryptoAlertHandler) TestNotify(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的提醒ID")
		return
	}
	if err := h.cryptoAlertService.TestNotify(userID.(uint64), id); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, "测试通知已发送")
}

func (h *CryptoAlertHandler) UpdateAsset(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的资产ID")
		return
	}
	var req model.UpdateCryptoAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	asset, err := h.cryptoAlertService.UpdateAsset(userID.(uint64), id, &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, asset)
}

func (h *CryptoAlertHandler) CreateAsset(c *gin.Context) {
	var req model.UpdateCryptoAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	asset, err := h.cryptoAlertService.CreateAsset(&req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, asset)
}

func (h *CryptoAlertHandler) DeleteAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的资产ID")
		return
	}
	if err := h.cryptoAlertService.DeleteAsset(id); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *CryptoAlertHandler) CopyAsset(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, response.ErrCodeValidationFailed, "无效的资产ID")
		return
	}
	var req model.CopyCryptoAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	asset, err := h.cryptoAlertService.CopyAsset(id, &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, asset)
}

func (h *CryptoAlertHandler) ListAssets(c *gin.Context) {
	assets, err := h.cryptoAlertService.ListAssets()
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, assets)
}

func (h *CryptoAlertHandler) ReorderAssets(c *gin.Context) {
	var req model.ReorderAssetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	if err := h.cryptoAlertService.ReorderAssets(req.AssetIDs); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *CryptoAlertHandler) NotifyAllAssets(c *gin.Context) {
	var req model.NotifyAllAssetsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	if err := h.cryptoAlertService.NotifyAllAssets(req.NotifyEnabled); err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, nil)
}

func (h *CryptoAlertHandler) GetPriceHistory(c *gin.Context) {
	symbol := strings.TrimSpace(c.Query("symbol"))
	baseCurrency := strings.TrimSpace(c.Query("baseCurrency"))
	if symbol == "" || baseCurrency == "" {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: symbol 和 baseCurrency 必填")
		return
	}
	limit := 200
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 10000 {
		limit = l
	}
	step := 1
	if s, err := strconv.Atoi(c.Query("step")); err == nil && s > 0 && s <= 100 {
		step = s
	}
	history := h.cryptoAlertService.GetPriceHistory(symbol, baseCurrency, limit*step)
	if step > 1 && len(history) > 0 {
		filtered := make([]service.PricePoint, 0, limit)
		for i := 0; i < len(history); i += step {
			filtered = append(filtered, history[i])
		}
		history = filtered
	}
	response.Success(c, history)
}

func (h *CryptoAlertHandler) GetKlines(c *gin.Context) {
	symbol := strings.TrimSpace(c.Query("symbol"))
	baseCurrency := strings.TrimSpace(c.Query("baseCurrency"))
	if symbol == "" || baseCurrency == "" {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: symbol 和 baseCurrency 必填")
		return
	}
	interval := c.Query("interval")
	if interval == "" {
		interval = "5m"
	}
	limit := 100
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 500 {
		limit = l
	}
	result, err := h.cryptoAlertService.GetKlines(symbol, baseCurrency, interval, limit)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	if len(result.Klines) > 0 {
		now := time.Now()
		lastTs := time.UnixMilli(result.Klines[len(result.Klines)-1].Timestamp)
		age := now.Sub(lastTs).Truncate(time.Second)
		h.logger.Info("K线 %s/%s %s 共%d条, 最新开盘=%s, 距当前=%v", symbol, baseCurrency, interval, len(result.Klines), lastTs.Format("15:04:05"), age)
	}
	response.Success(c, result)
}

func (h *CryptoAlertHandler) AnalyzeKlines(c *gin.Context) {
	var req model.KlineAnalysisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: "+err.Error())
		return
	}
	userID, _ := c.Get("userID")
	result, err := h.cryptoAlertService.AnalyzeKlines(userID.(uint64), &req)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, result)
}

func (h *CryptoAlertHandler) ListKlineAnalyses(c *gin.Context) {
	symbol := strings.TrimSpace(c.Query("symbol"))
	baseCurrency := strings.TrimSpace(c.Query("baseCurrency"))
	if symbol == "" || baseCurrency == "" {
		response.Error(c, response.ErrCodeValidationFailed, "参数错误: symbol 和 baseCurrency 必填")
		return
	}
	result, err := h.cryptoAlertService.ListKlineAnalyses(symbol, baseCurrency)
	if err != nil {
		response.HandleError(c, h.logger, err)
		return
	}
	response.Success(c, result)
}
