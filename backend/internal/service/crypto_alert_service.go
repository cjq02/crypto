package service

import (
	"crypto-api/internal/errors"
	"crypto-api/internal/logger"
	"crypto-api/internal/model"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type CryptoAlertService struct {
	db              *gorm.DB
	marketPrice     *MarketPriceService
	feishu          *FeishuService
	logger          *logger.Logger
	snapshotStore   *PriceSnapshotStore
	systemConfigSvc *SystemConfigService
	aiClient        *AIClient
	aiModelService  *AIModelService
}

func NewCryptoAlertService(db *gorm.DB, marketPrice *MarketPriceService, feishu *FeishuService, appLogger *logger.Logger, snapshotStore *PriceSnapshotStore, systemConfigSvc *SystemConfigService, aiClient *AIClient, aiModelService *AIModelService) *CryptoAlertService {
	return &CryptoAlertService{
		db:              db,
		marketPrice:     marketPrice,
		feishu:          feishu,
		logger:          appLogger,
		snapshotStore:   snapshotStore,
		systemConfigSvc: systemConfigSvc,
		aiClient:        aiClient,
		aiModelService:  aiModelService,
	}
}

func normalizeAlertPayload(symbol string, baseCurrency string, repeatMode string, notificationChannel string, target *string, remark *string) (string, string, string, string, *string, *string) {
	symbol = normalizeAssetSymbol(symbol)
	baseCurrency = normalizeBaseCurrency(baseCurrency)
	if repeatMode == "" {
		repeatMode = model.CryptoAlertRepeatOnce
	}
	if notificationChannel == "" {
		notificationChannel = model.CryptoAlertChannelFeishuApp
	}
	if target != nil {
		value := strings.TrimSpace(*target)
		if value == "" {
			target = nil
		} else {
			target = &value
		}
	}
	if remark != nil {
		value := strings.TrimSpace(*remark)
		if value == "" {
			remark = nil
		} else {
			remark = &value
		}
	}
	return symbol, baseCurrency, repeatMode, notificationChannel, target, remark
}

func validateAlertRequest(alertType string, conditionType string, targetPrice float64, movementPercent *float64, windowMinutes *int, consecutivePeriods *int, reversalPeriods *int, windowHours *int, minPrice *float64, maxPrice *float64) error {
	if alertType == "" || alertType == model.CryptoAlertTypeThreshold {
		if conditionType != model.CryptoAlertConditionGTE && conditionType != model.CryptoAlertConditionLTE {
			return errors.NewValidationError("阈值提醒必须指定触发条件(gte/lte)")
		}
		if targetPrice <= 0 {
			return errors.NewValidationError("阈值提醒必须指定目标价格")
		}
		return nil
	}
	if alertType == model.CryptoAlertTypeRange {
		if minPrice == nil || *minPrice <= 0 {
			return errors.NewValidationError("区间提醒必须指定最低价(>0)")
		}
		if maxPrice == nil || *maxPrice <= 0 {
			return errors.NewValidationError("区间提醒必须指定最高价(>0)")
		}
		if *minPrice >= *maxPrice {
			return errors.NewValidationError("区间提醒最低价必须小于最高价")
		}
		return nil
	}
	if alertType == model.CryptoAlertTypeMovement {
		if movementPercent == nil || *movementPercent <= 0 || *movementPercent > 100 {
			return errors.NewValidationError("异动提醒必须指定有效百分比(0-100)")
		}
		if windowMinutes == nil || *windowMinutes < 1 || *windowMinutes > 1440 {
			return errors.NewValidationError("异动提醒必须指定有效时间窗口(1-1440分钟)")
		}
		return nil
	}
	if alertType == model.CryptoAlertTypeConsecutiveUp || alertType == model.CryptoAlertTypeConsecutiveDown {
		if consecutivePeriods == nil || *consecutivePeriods < 2 || *consecutivePeriods > 100 {
			return errors.NewValidationError("必须指定有效连续周期数(2-100)")
		}
		return nil
	}
	if alertType == model.CryptoAlertTypeBounce || alertType == model.CryptoAlertTypePeakDrop {
		if consecutivePeriods == nil || *consecutivePeriods < 2 || *consecutivePeriods > 100 {
			return errors.NewValidationError("必须指定有效连续周期数(2-100)")
		}
		if reversalPeriods == nil || *reversalPeriods < 1 || *reversalPeriods > 100 {
			return errors.NewValidationError("必须指定有效反转周期数(1-100)")
		}
		return nil
	}
	if alertType == model.CryptoAlertTypeNewHigh || alertType == model.CryptoAlertTypeNewLow {
		if windowHours == nil || *windowHours < 1 || *windowHours > 24 {
			return errors.NewValidationError("新高/新低提醒必须指定有效周期(1-24小时)")
		}
		return nil
	}
	return errors.NewValidationError("无效的提醒类型")
}

func normalizePollIntervalSeconds(value int) int {
	if value < 10 {
		return 60
	}
	return value
}

func (s *CryptoAlertService) resetAssetPollingState(assetID uint64) error {
	if assetID == 0 {
		return nil
	}
	if err := s.db.Model(&model.CryptoAsset{}).Where("id = ?", assetID).Update("last_polled_at", nil).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	return nil
}

func (s *CryptoAlertService) listQuery(userID uint64) *gorm.DB {
	return s.db.Preload("Asset").Where("user_id = ?", userID)
}

func (s *CryptoAlertService) List(userID uint64) ([]model.CryptoPriceAlert, error) {
	var alerts []model.CryptoPriceAlert
	if err := s.listQuery(userID).Order("created_at DESC").Find(&alerts).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return alerts, nil
}

func (s *CryptoAlertService) ListGrouped(userID uint64) ([]model.CryptoPriceAlertGroup, error) {
	var assets []model.CryptoAsset
	if err := s.db.Where("is_visible = ?", true).Order("is_pinned DESC, sort_order ASC, id ASC").Find(&assets).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if len(assets) == 0 {
		return nil, nil
	}

	seen := make(map[string]bool)
	deduped := make([]model.CryptoAsset, 0, len(assets))
	for _, a := range assets {
		key := a.Symbol + "/" + a.BaseCurrency
		if seen[key] {
			continue
		}
		seen[key] = true
		deduped = append(deduped, a)
	}

	var alerts []model.CryptoPriceAlert
	if err := s.db.Preload("Asset").Where("user_id = ?", userID).Order("created_at DESC").Find(&alerts).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}

	alertsByAsset := make(map[uint64][]model.CryptoPriceAlert, len(deduped))
	for _, alert := range alerts {
		alertsByAsset[alert.AssetID] = append(alertsByAsset[alert.AssetID], alert)
	}

	groups := make([]model.CryptoPriceAlertGroup, 0, len(deduped))
	for _, asset := range deduped {
		assetAlerts := alertsByAsset[asset.ID]
		groupAlerts := make([]model.CryptoPriceAlert, len(assetAlerts))
		for i, a := range assetAlerts {
			a.Asset = nil
			groupAlerts[i] = a
		}
		groups = append(groups, model.CryptoPriceAlertGroup{
			Asset:        &asset,
			Symbol:       asset.Symbol,
			BaseCurrency: asset.BaseCurrency,
			Alerts:       groupAlerts,
		})
	}

	for i := range groups {
		streak := s.snapshotStore.CurrentStreak(groups[i].Symbol, groups[i].BaseCurrency)
		groups[i].Streak = &model.StreakInfo{Up: streak.Up, Down: streak.Down}
		changes := s.snapshotStore.GetChangesForWindows(groups[i].Symbol, groups[i].BaseCurrency)
		groups[i].PriceChanges = make([]model.PriceChangeItem, 0, len(changes))
		for _, c := range changes {
			groups[i].PriceChanges = append(groups[i].PriceChanges, model.PriceChangeItem{
				WindowMinutes: c.WindowMinutes,
				Pct:           c.Pct,
			})
		}
	}
	return groups, nil
}

func (s *CryptoAlertService) GetByID(userID uint64, id uint64) (*model.CryptoPriceAlert, error) {
	var alert model.CryptoPriceAlert
	if err := s.db.Preload("Asset").Where("user_id = ? AND id = ?", userID, id).First(&alert).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("提醒不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	return &alert, nil
}

func (s *CryptoAlertService) findOrCreateAsset(symbol string, baseCurrency string, pollIntervalSeconds int) (*model.CryptoAsset, error) {
	exchangeName := s.marketPrice.ProviderName()
	if exchangeName == "" {
		exchangeName = "gate"
	}
	var asset model.CryptoAsset
	err := s.db.Where("symbol = ? AND base_currency = ? AND exchange_name = ?", symbol, baseCurrency, exchangeName).First(&asset).Error
	if err == nil {
		return &asset, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errors.NewDatabaseError(err)
	}

	asset = model.CryptoAsset{
		Symbol:              symbol,
		BaseCurrency:        baseCurrency,
		ExchangeName:        exchangeName,
		PollIntervalSeconds: normalizePollIntervalSeconds(pollIntervalSeconds),
	}
	if err := s.db.Create(&asset).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return &asset, nil
}

func (s *CryptoAlertService) findOrCreateAssetWithTx(tx *gorm.DB, symbol string, baseCurrency string, pollIntervalSeconds int) (*model.CryptoAsset, error) {
	exchangeName := s.marketPrice.ProviderName()
	if exchangeName == "" {
		exchangeName = "gate"
	}
	var asset model.CryptoAsset
	err := tx.Where("symbol = ? AND base_currency = ? AND exchange_name = ?", symbol, baseCurrency, exchangeName).First(&asset).Error
	if err == nil {
		return &asset, nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errors.NewDatabaseError(err)
	}

	asset = model.CryptoAsset{
		Symbol:              symbol,
		BaseCurrency:        baseCurrency,
		ExchangeName:        exchangeName,
		PollIntervalSeconds: normalizePollIntervalSeconds(pollIntervalSeconds),
	}
	if err := tx.Create(&asset).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return &asset, nil
}

func (s *CryptoAlertService) CreateAsset(req *model.UpdateCryptoAssetRequest) (*model.CryptoAsset, error) {
	symbol := strings.ToUpper(strings.TrimSpace(req.Symbol))
	if symbol == "" {
		return nil, errors.NewValidationError("币种不能为空")
	}
	baseCurrency := strings.ToUpper(strings.TrimSpace(req.BaseCurrency))
	if baseCurrency == "" {
		baseCurrency = "USDT"
	}
	exchangeName := strings.TrimSpace(req.ExchangeName)
	if exchangeName == "" {
		exchangeName = s.marketPrice.ProviderName()
		if exchangeName == "" {
			exchangeName = "gate"
		}
	}

	var existing model.CryptoAsset
	err := s.db.Where("symbol = ? AND base_currency = ? AND exchange_name = ?", symbol, baseCurrency, exchangeName).First(&existing).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errors.NewDatabaseError(err)
	}
	if existing.ID != 0 {
		return nil, errors.NewValidationError("该币种资产已存在")
	}

	pollIntervalSeconds := normalizePollIntervalSeconds(req.PollIntervalSeconds)

	isVisible := true
	isPinned := false
	notifyEnabled := true
	if req.IsVisible != nil {
		isVisible = *req.IsVisible
	}
	if req.IsPinned != nil {
		isPinned = *req.IsPinned
	}
	if req.NotifyEnabled != nil {
		notifyEnabled = *req.NotifyEnabled
	}

	asset := model.CryptoAsset{
		Symbol:              symbol,
		BaseCurrency:        baseCurrency,
		ExchangeName:        exchangeName,
		PollIntervalSeconds: pollIntervalSeconds,
		DisplayName:         req.DisplayName,
		BuyPrice:            req.BuyPrice,
		BuyTime:             req.BuyTime,
		IsVisible:           isVisible,
		IsPinned:            isPinned,
		NotifyEnabled:       notifyEnabled,
	}
	if err := s.db.Create(&asset).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return &asset, nil
}

func (s *CryptoAlertService) UpdateAsset(userID uint64, assetID uint64, req *model.UpdateCryptoAssetRequest) (*model.CryptoAsset, error) {
	var asset model.CryptoAsset
	if err := s.db.First(&asset, assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("资产不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}

	updates := map[string]interface{}{}
	if req.Symbol != "" {
		updates["symbol"] = strings.ToUpper(strings.TrimSpace(req.Symbol))
	}
	if req.BaseCurrency != "" {
		updates["base_currency"] = strings.ToUpper(strings.TrimSpace(req.BaseCurrency))
	}
	if req.PollIntervalSeconds > 0 {
		updates["poll_interval_seconds"] = normalizePollIntervalSeconds(req.PollIntervalSeconds)
	}
	if req.ExchangeName != "" {
		updates["exchange_name"] = strings.TrimSpace(req.ExchangeName)
	}
	if req.DisplayName != nil {
		updates["display_name"] = req.DisplayName
	}
	updates["buy_price"] = req.BuyPrice
	updates["buy_time"] = req.BuyTime
	if req.IsVisible != nil {
		updates["is_visible"] = *req.IsVisible
	}
	if req.NotifyEnabled != nil {
		updates["notify_enabled"] = *req.NotifyEnabled
	}
	if req.IsPinned != nil {
		updates["is_pinned"] = *req.IsPinned
	}
	if req.SortOrder != nil {
		updates["sort_order"] = *req.SortOrder
	}

	if len(updates) == 0 {
		return &asset, nil
	}

	if err := s.db.Model(&asset).Updates(updates).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if err := s.db.First(&asset, assetID).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return &asset, nil
}

func (s *CryptoAlertService) DeleteAsset(assetID uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var asset model.CryptoAsset
		if err := tx.First(&asset, assetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return errors.NewNotFoundError("资产不存在")
			}
			return errors.NewDatabaseError(err)
		}
		if err := tx.Where("asset_id = ?", assetID).Delete(&model.CryptoPriceAlert{}).Error; err != nil {
			return errors.NewDatabaseError(err)
		}
		if err := tx.Delete(&asset).Error; err != nil {
			return errors.NewDatabaseError(err)
		}
		return nil
	})
}

func (s *CryptoAlertService) CopyAsset(assetID uint64, req *model.CopyCryptoAssetRequest) (*model.CryptoAsset, error) {
	var source model.CryptoAsset
	if err := s.db.First(&source, assetID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("源资产不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}

	var sourceAlerts []model.CryptoPriceAlert
	if err := s.db.Where("asset_id = ?", assetID).Find(&sourceAlerts).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}

	symbol := strings.ToUpper(strings.TrimSpace(req.Symbol))
	if symbol == "" {
		return nil, errors.NewValidationError("币种不能为空")
	}
	baseCurrency := strings.ToUpper(strings.TrimSpace(req.BaseCurrency))
	if baseCurrency == "" {
		baseCurrency = source.BaseCurrency
	}

	var latestPrice float64
	hasThreshold := false
	for _, a := range sourceAlerts {
		if a.AlertType == model.CryptoAlertTypeThreshold {
			hasThreshold = true
			break
		}
	}
	if hasThreshold {
		_, price, priceErr := s.marketPrice.GetLatestPrice(symbol, baseCurrency)
		if priceErr != nil {
			return nil, errors.NewInternalError("获取最新价格失败", priceErr)
		}
		latestPrice = price
	}

	var result model.CryptoAsset
	err := s.db.Transaction(func(tx *gorm.DB) error {
		existing, err := s.findOrCreateAssetWithTx(tx, symbol, baseCurrency, source.PollIntervalSeconds)
		if err != nil {
			return err
		}
		result = *existing
		if len(sourceAlerts) == 0 {
			return nil
		}

		now := time.Now()
		for _, src := range sourceAlerts {
			alert := model.CryptoPriceAlert{
				UserID:              src.UserID,
				AssetID:             existing.ID,
				AlertType:           src.AlertType,
				MovementPercent:     src.MovementPercent,
				WindowMinutes:       src.WindowMinutes,
				ConsecutivePeriods:  src.ConsecutivePeriods,
				ReversalPeriods:     src.ReversalPeriods,
				WindowHours:         src.WindowHours,
				TriggerThreshold:    src.TriggerThreshold,
				MovementDirection:   src.MovementDirection,
				ConditionType:       src.ConditionType,
				TargetPrice:         src.TargetPrice,
				MinPrice:            src.MinPrice,
				MaxPrice:            src.MaxPrice,
				RepeatMode:          src.RepeatMode,
				CooldownMinutes:     src.CooldownMinutes,
				IsEnabled:           src.IsEnabled,
				NotificationChannel: src.NotificationChannel,
				NotificationTarget:  src.NotificationTarget,
				Remark:              src.Remark,
				StartFromAt:         &now,
				CreatedAt:           now,
				UpdatedAt:           now,
			}
			if src.AlertType == model.CryptoAlertTypeThreshold && latestPrice > 0 {
				switch src.ConditionType {
				case model.CryptoAlertConditionGTE:
					alert.TargetPrice = latestPrice * 1.05
				case model.CryptoAlertConditionLTE:
					alert.TargetPrice = latestPrice * 0.95
				}
			}
			if err := tx.Create(&alert).Error; err != nil {
				return errors.NewDatabaseError(err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *CryptoAlertService) ListAssets() ([]model.CryptoAsset, error) {
	var assets []model.CryptoAsset
	if err := s.db.Order("is_visible DESC, is_pinned DESC, sort_order ASC, id ASC").Find(&assets).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	seen := make(map[string]bool)
	result := make([]model.CryptoAsset, 0, len(assets))
	for _, a := range assets {
		key := a.Symbol + "/" + a.BaseCurrency
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, a)
	}
	return result, nil
}

func (s *CryptoAlertService) ReorderAssets(assetIDs []uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		for index, id := range assetIDs {
			if err := tx.Model(&model.CryptoAsset{}).Where("id = ?", id).Update("sort_order", index).Error; err != nil {
				return errors.NewDatabaseError(err)
			}
		}
		return nil
	})
}

func (s *CryptoAlertService) NotifyAllAssets(notifyEnabled bool) error {
	return s.db.Model(&model.CryptoAsset{}).Update("notify_enabled", notifyEnabled).Error
}

func (s *CryptoAlertService) Create(userID uint64, req *model.CreateCryptoPriceAlertRequest) (*model.CryptoPriceAlert, error) {
	symbol, baseCurrency, repeatMode, channel, target, remark := normalizeAlertPayload(req.Symbol, req.BaseCurrency, req.RepeatMode, req.NotificationChannel, req.NotificationTarget, req.Remark)
	if symbol == "" {
		return nil, errors.NewValidationError("币种不能为空")
	}
	if channel == model.CryptoAlertChannelFeishuApp && s.feishu.ResolveTarget(target) == "" {
		return nil, errors.NewValidationError("飞书接收人不能为空")
	}
	if err := validateAlertRequest(req.AlertType, req.ConditionType, req.TargetPrice, req.MovementPercent, req.WindowMinutes, req.ConsecutivePeriods, req.ReversalPeriods, req.WindowHours, req.MinPrice, req.MaxPrice); err != nil {
		return nil, err
	}

	asset, err := s.findOrCreateAsset(symbol, baseCurrency, req.PollIntervalSeconds)
	if err != nil {
		return nil, err
	}
	now := time.Now()

	alertType := req.AlertType
	if alertType == "" {
		alertType = model.CryptoAlertTypeThreshold
	}
	conditionType := req.ConditionType
	if conditionType == "" {
		if alertType == model.CryptoAlertTypeRange {
			conditionType = "range"
		} else {
			conditionType = model.CryptoAlertConditionGTE
		}
	}
	alert := &model.CryptoPriceAlert{
		UserID:              userID,
		AlertType:           alertType,
		MovementPercent:     req.MovementPercent,
		MovementDirection:   req.MovementDirection,
		WindowMinutes:       req.WindowMinutes,
		ConsecutivePeriods:  req.ConsecutivePeriods,
		ReversalPeriods:     req.ReversalPeriods,
		WindowHours:         req.WindowHours,
		AssetID:             asset.ID,
		Asset:               asset,
		ConditionType:       conditionType,
		TargetPrice:         req.TargetPrice,
		MinPrice:            req.MinPrice,
		MaxPrice:            req.MaxPrice,
		RepeatMode:          repeatMode,
		CooldownMinutes:     req.CooldownMinutes,
		IsEnabled:           true,
		StartFromAt:         &now,
		NotificationChannel: channel,
		NotificationTarget:  target,
		Remark:              remark,
	}
	if alert.CooldownMinutes == 0 {
		alert.CooldownMinutes = 10
	}
	if err := s.db.Create(alert).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if err := s.resetAssetPollingState(asset.ID); err != nil {
		return nil, err
	}
	return s.GetByID(userID, alert.ID)
}

func (s *CryptoAlertService) Update(userID uint64, id uint64, req *model.UpdateCryptoPriceAlertRequest) (*model.CryptoPriceAlert, error) {
	alert, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	symbol, baseCurrency, repeatMode, channel, target, remark := normalizeAlertPayload(req.Symbol, req.BaseCurrency, req.RepeatMode, req.NotificationChannel, req.NotificationTarget, req.Remark)
	if channel == model.CryptoAlertChannelFeishuApp && s.feishu.ResolveTarget(target) == "" {
		return nil, errors.NewValidationError("飞书接收人不能为空")
	}
	if err := validateAlertRequest(req.AlertType, req.ConditionType, req.TargetPrice, req.MovementPercent, req.WindowMinutes, req.ConsecutivePeriods, req.ReversalPeriods, req.WindowHours, req.MinPrice, req.MaxPrice); err != nil {
		return nil, err
	}

	asset, err := s.findOrCreateAsset(symbol, baseCurrency, req.PollIntervalSeconds)
	if err != nil {
		return nil, err
	}
	now := time.Now()

	alertType := req.AlertType
	if alertType == "" {
		alertType = model.CryptoAlertTypeThreshold
	}
	alert.AlertType = alertType
	alert.MovementPercent = req.MovementPercent
	alert.MovementDirection = req.MovementDirection
	alert.WindowMinutes = req.WindowMinutes
	alert.ConsecutivePeriods = req.ConsecutivePeriods
	alert.ReversalPeriods = req.ReversalPeriods
	alert.WindowHours = req.WindowHours
	if alertType == model.CryptoAlertTypeThreshold {
		alert.ConditionType = req.ConditionType
		alert.TargetPrice = req.TargetPrice
	} else if alertType == model.CryptoAlertTypeRange {
		alert.ConditionType = "range"
		alert.MinPrice = req.MinPrice
		alert.MaxPrice = req.MaxPrice
	}
	alert.AssetID = asset.ID
	alert.Asset = asset
	alert.RepeatMode = repeatMode
	alert.CooldownMinutes = req.CooldownMinutes
	alert.StartFromAt = &now
	alert.NotificationChannel = channel
	alert.NotificationTarget = target
	alert.Remark = remark

	if err := s.db.Save(alert).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if err := s.resetAssetPollingState(asset.ID); err != nil {
		return nil, err
	}
	return s.GetByID(userID, alert.ID)
}

func (s *CryptoAlertService) UpdateEnabled(userID uint64, id uint64, isEnabled bool) (*model.CryptoPriceAlert, error) {
	alert, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	alert.IsEnabled = isEnabled
	if err := s.db.Save(alert).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if isEnabled {
		if err := s.resetAssetPollingState(alert.AssetID); err != nil {
			return nil, err
		}
	}
	return s.GetByID(userID, alert.ID)
}

func (s *CryptoAlertService) ResetStartFrom(userID uint64, id uint64) (*model.CryptoPriceAlert, error) {
	alert, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	alert.StartFromAt = &now
	if err := s.db.Save(alert).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	if err := s.resetAssetPollingState(alert.AssetID); err != nil {
		return nil, err
	}
	return s.GetByID(userID, alert.ID)
}

func (s *CryptoAlertService) Delete(userID uint64, id uint64) error {
	alert, err := s.GetByID(userID, id)
	if err != nil {
		return err
	}
	if err := s.db.Delete(alert).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	return nil
}

func (s *CryptoAlertService) ListLogs(userID uint64, alertID uint64) ([]model.CryptoPriceAlertLog, error) {
	if _, err := s.GetByID(userID, alertID); err != nil {
		return nil, err
	}
	var logs []model.CryptoPriceAlertLog
	if err := s.db.Where("user_id = ? AND alert_id = ?", userID, alertID).Order("triggered_at DESC, id DESC").Limit(100).Find(&logs).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return logs, nil
}

func (s *CryptoAlertService) TestNotify(userID uint64, alertID uint64) error {
	alert, err := s.GetByID(userID, alertID)
	if err != nil {
		return err
	}
	price := alert.TargetPrice
	if alert.AlertType == model.CryptoAlertTypeMovement && alert.Asset != nil && alert.Asset.LastPrice != nil {
		price = *alert.Asset.LastPrice
	}
	if alert.AlertType == model.CryptoAlertTypeRange {
		if alert.MinPrice != nil {
			price = *alert.MinPrice
		} else if alert.Asset != nil && alert.Asset.LastPrice != nil {
			price = *alert.Asset.LastPrice
		}
	}
	message := s.buildNotificationMessage(alert, price, time.Now())
	target := s.feishu.ResolveTarget(alert.NotificationTarget)
	if alert.Asset != nil && !alert.Asset.NotifyEnabled {
		return errors.NewValidationError("该资产已关闭飞书通知")
	}
	if s.systemConfigSvc != nil && !s.systemConfigSvc.IsCryptoFeishuNotifyEnabled() {
		return errors.NewValidationError("飞书通知全局已关闭")
	}
	return s.feishu.SendTextMessage(target, message)
}

func (s *CryptoAlertService) GetPriceHistory(symbol, baseCurrency string, limit int) []PricePoint {
	return s.snapshotStore.GetRecentPriceHistory(symbol, baseCurrency, limit)
}

func (s *CryptoAlertService) GetKlines(symbol, baseCurrency, interval string, limit int) (*model.KlineResponse, error) {
	klines, err := s.marketPrice.GetKlines(symbol, baseCurrency, interval, limit)
	if err != nil {
		return nil, err
	}
	return &model.KlineResponse{
		Klines: klines,
		RSI6:   calculateRSI(klines, 6),
		RSI14:  calculateRSI(klines, 14),
	}, nil
}

func calculateRSI(klines []model.KlinePoint, period int) *float64 {
	if len(klines) < period+1 {
		return nil
	}

	gains := make([]float64, len(klines)-1)
	losses := make([]float64, len(klines)-1)
	for i := 1; i < len(klines); i++ {
		change := klines[i].Close - klines[i-1].Close
		if change > 0 {
			gains[i-1] = change
		} else {
			losses[i-1] = -change
		}
	}

	avgGain := mean(gains[:period])
	avgLoss := mean(losses[:period])

	for i := period; i < len(gains); i++ {
		avgGain = (avgGain*float64(period-1) + gains[i]) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + losses[i]) / float64(period)
	}

	if avgLoss == 0 {
		if avgGain == 0 {
			v := 50.0
			return &v
		}
		v := 100.0
		return &v
	}
	rs := avgGain / avgLoss
	rsi := 100.0 - (100.0 / (1.0 + rs))
	rsi = math.Round(rsi*10) / 10
	return &rsi
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func (s *CryptoAlertService) StartPolling(interval time.Duration) {
	if interval <= 0 {
		interval = 60 * time.Second
	}

	go func() {
		s.runPollCycle()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			s.runPollCycle()
		}
	}()
}

func (s *CryptoAlertService) runPollCycle() {
	var assets []model.CryptoAsset
	if err := s.db.Where("is_visible = ?", true).Find(&assets).Error; err != nil {
		s.logger.Error("币价提醒查询资产失败: %v", err)
		return
	}
	if len(assets) == 0 {
		s.logger.Info("币价提醒: 无可轮询的资产")
		return
	}
	s.logger.Info("币价提醒: 开始轮询 %d 个资产", len(assets))

	priceMap := make(map[string]float64, len(assets))
	now := time.Now()

	for _, asset := range assets {
		a := asset
		if !s.shouldPollAsset(&a, now) {
			continue
		}
		symbol := a.Symbol
		baseCurrency := a.BaseCurrency
		key := buildTradingPair(symbol, baseCurrency)
		if _, ok := priceMap[key]; ok {
			continue
		}
		s.logger.Info("币价提醒: 拉取行情 %s/%s", symbol, baseCurrency)
		tradingPair, price, err := s.marketPrice.GetLatestPrice(symbol, baseCurrency)
		if err != nil {
			s.logger.Warn("币价提醒拉取失败 symbol=%s/%s err=%v", symbol, baseCurrency, err)
			continue
		}
		priceMap[tradingPair] = price
		s.snapshotStore.Push(symbol, baseCurrency, price)
		if err := s.db.Model(&model.CryptoAsset{}).Where("id = ?", a.ID).Updates(map[string]interface{}{
			"last_price":      price,
			"last_checked_at": now,
			"last_polled_at":  now,
		}).Error; err != nil {
			s.logger.Warn("更新资产行情缓存失败 assetID=%d err=%v", a.ID, err)
		}
	}

	var alerts []model.CryptoPriceAlert
	if err := s.db.Preload("Asset").Where("is_enabled = ?", true).Find(&alerts).Error; err != nil {
		s.logger.Error("币价提醒查询规则失败: %v", err)
		return
	}

	for _, alert := range alerts {
		key := buildTradingPair(alert.Symbol(), alert.BaseCurrency())
		price, ok := priceMap[key]
		if !ok {
			continue
		}
		if alert.AlertType == model.CryptoAlertTypeMovement {
			pct := 0.0
			if alert.MovementPercent != nil {
				pct = *alert.MovementPercent
			}
			s.logger.Info("币价提醒: %s/%s 异动 幅度=%.0f%% 当前=%f", alert.Symbol(), alert.BaseCurrency(), pct, price)
		} else if alert.AlertType == model.CryptoAlertTypeRange {
			minP := "?"
			maxP := "?"
			if alert.MinPrice != nil { minP = formatPriceMsg(*alert.MinPrice) }
			if alert.MaxPrice != nil { maxP = formatPriceMsg(*alert.MaxPrice) }
			s.logger.Info("币价提醒: %s/%s 区间 [%s,%s] 当前=%f", alert.Symbol(), alert.BaseCurrency(), minP, maxP, price)
		} else {
		}
		if err := s.processAlert(&alert, price, now); err != nil {
			s.logger.Warn("币价提醒处理失败 alertID=%d err=%v", alert.ID, err)
		}
	}
}

func (s *CryptoAlertService) shouldPollAsset(asset *model.CryptoAsset, now time.Time) bool {
	if asset == nil {
		return false
	}
	intervalSeconds := normalizePollIntervalSeconds(asset.PollIntervalSeconds)
	if asset.LastPolledAt == nil {
		return true
	}
	return asset.LastPolledAt.Add(time.Duration(intervalSeconds) * time.Second).Before(now)
}

func (s *CryptoAlertService) processAlert(alert *model.CryptoPriceAlert, price float64, now time.Time) error {
	if !s.isAlertActive(alert, now) {
		s.logger.Info("币价提醒: 规则 %d 冷却中 startFromAt=%v", alert.ID, alert.StartFromAt)
		return nil
	}

	var triggered bool
	var triggerPrice float64
	if alert.AlertType == model.CryptoAlertTypeMovement {
		triggered, triggerPrice = s.matchesMovementCondition(alert, price)
		if triggered {
			s.logger.Info("币价提醒: 异动规则 %d 触发 变化=%.2f%% 当前=%f", alert.ID, *alert.MovementPercent, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeConsecutiveUp {
		periods := 2
		if alert.ConsecutivePeriods != nil {
			periods = *alert.ConsecutivePeriods
		}
		triggered = s.snapshotStore.ConsecutiveUp(alert.Symbol(), alert.BaseCurrency(), periods)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 连涨规则 %d 触发 周期=%d 当前=%f", alert.ID, periods, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeConsecutiveDown {
		periods := 2
		if alert.ConsecutivePeriods != nil {
			periods = *alert.ConsecutivePeriods
		}
		triggered = s.snapshotStore.ConsecutiveDown(alert.Symbol(), alert.BaseCurrency(), periods)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 连跌规则 %d 触发 周期=%d 当前=%f", alert.ID, periods, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeBounce {
		downPeriods := 3
		upPeriods := 1
		if alert.ConsecutivePeriods != nil { downPeriods = *alert.ConsecutivePeriods }
		if alert.ReversalPeriods != nil { upPeriods = *alert.ReversalPeriods }
		triggered = s.snapshotStore.Bounce(alert.Symbol(), alert.BaseCurrency(), downPeriods, upPeriods)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 触底反弹规则 %d 触发 跌=%d 反弹=%d 当前=%f", alert.ID, downPeriods, upPeriods, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypePeakDrop {
		upPeriods := 3
		downPeriods := 1
		if alert.ConsecutivePeriods != nil { upPeriods = *alert.ConsecutivePeriods }
		if alert.ReversalPeriods != nil { downPeriods = *alert.ReversalPeriods }
		triggered = s.snapshotStore.PeakDrop(alert.Symbol(), alert.BaseCurrency(), upPeriods, downPeriods)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 冲高回落规则 %d 触发 涨=%d 回落=%d 当前=%f", alert.ID, upPeriods, downPeriods, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeNewHigh {
		hours := 24
		if alert.WindowHours != nil { hours = *alert.WindowHours }
		triggered = s.snapshotStore.NewHigh(alert.Symbol(), alert.BaseCurrency(), hours)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 新高规则 %d 触发 %d小时 当前=%f", alert.ID, hours, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeNewLow {
		hours := 24
		if alert.WindowHours != nil { hours = *alert.WindowHours }
		triggered = s.snapshotStore.NewLow(alert.Symbol(), alert.BaseCurrency(), hours)
		triggerPrice = price
		if triggered {
			s.logger.Info("币价提醒: 新低规则 %d 触发 %d小时 当前=%f", alert.ID, hours, price)
		}
	} else if alert.AlertType == model.CryptoAlertTypeRange {
		if alert.MinPrice == nil || alert.MaxPrice == nil {
			return nil
		}
		minP := *alert.MinPrice
		maxP := *alert.MaxPrice
		if price >= minP && price <= maxP {
			return nil
		}
		triggered = true
		triggerPrice = price
		s.logger.Info("币价提醒: 区间规则 %d 触发 price=%f 区间=[%f,%f]", alert.ID, price, minP, maxP)
	} else {
		if !s.matchesCondition(alert, price) {
			return nil
		}
		triggered = true
		triggerPrice = price
		s.logger.Info("币价提醒: 规则 %d 触发 目标=%f 当前=%f", alert.ID, alert.TargetPrice, price)
	}
	if !triggered {
		return nil
	}

	message := s.buildNotificationMessage(alert, triggerPrice, now)
	target := s.feishu.ResolveTarget(alert.NotificationTarget)
	var notifyErr error
	status := model.CryptoAlertNotifySuccess
	if alert.Asset != nil && !alert.Asset.NotifyEnabled {
		status = model.CryptoAlertNotifySkipped
		s.logger.Info("币价提醒: 规则 %d 飞书通知已关闭 asset=%s/%s", alert.ID, alert.Symbol(), alert.BaseCurrency())
	} else if s.systemConfigSvc != nil && !s.systemConfigSvc.IsCryptoFeishuNotifyEnabled() {
		status = model.CryptoAlertNotifySkipped
		s.logger.Info("币价提醒: 规则 %d 飞书通知全局已关闭", alert.ID)
	} else {
		notifyErr = s.feishu.SendTextMessage(target, message)
	}
	var notifyErrorText *string
	if notifyErr != nil {
		status = model.CryptoAlertNotifyFailed
		msg := notifyErr.Error()
		if len(msg) > 512 {
			msg = msg[:512]
		}
		notifyErrorText = &msg
		s.logger.Warn("币价提醒: 规则 %d 飞书发送失败 target=%s err=%s", alert.ID, target, msg)
	} else {
		s.logger.Info("币价提醒: 规则 %d 飞书发送成功 target=%s", alert.ID, target)
	}

	logConditionType := alert.ConditionType
	logTargetPrice := alert.TargetPrice
	if alert.AlertType == model.CryptoAlertTypeMovement {
		logConditionType = "movement"
		if alert.MovementPercent != nil {
			logTargetPrice = *alert.MovementPercent
		}
	} else if alert.AlertType == model.CryptoAlertTypeConsecutiveUp || alert.AlertType == model.CryptoAlertTypeConsecutiveDown {
		logConditionType = alert.AlertType
		if alert.ConsecutivePeriods != nil {
			logTargetPrice = float64(*alert.ConsecutivePeriods)
		}
	} else if alert.AlertType == model.CryptoAlertTypeBounce || alert.AlertType == model.CryptoAlertTypePeakDrop {
		logConditionType = alert.AlertType
		if alert.ConsecutivePeriods != nil {
			logTargetPrice = float64(*alert.ConsecutivePeriods)
		}
	} else if alert.AlertType == model.CryptoAlertTypeNewHigh || alert.AlertType == model.CryptoAlertTypeNewLow {
		logConditionType = alert.AlertType
		if alert.WindowHours != nil {
			logTargetPrice = float64(*alert.WindowHours)
		}
	} else if alert.AlertType == model.CryptoAlertTypeRange {
		logConditionType = "range"
		logTargetPrice = price
	}
	logEntry := &model.CryptoPriceAlertLog{
		AlertID:          alert.ID,
		UserID:           alert.UserID,
		Symbol:           alert.Symbol(),
		BaseCurrency:     alert.BaseCurrency(),
		TriggerPrice:     price,
		TargetPrice:      logTargetPrice,
		ConditionType:    logConditionType,
		NotifyStatus:     status,
		NotifyError:      notifyErrorText,
		NotificationBody: &message,
		TriggeredAt:      now,
		CreatedAt:        now,
	}
	if err := s.db.Create(logEntry).Error; err != nil {
		return errors.NewDatabaseError(err)
	}

	updates := map[string]interface{}{
		"start_from_at": now.Add(time.Duration(alert.CooldownMinutes) * time.Minute),
	}
	if notifyErr == nil && alert.RepeatMode == model.CryptoAlertRepeatOnce {
		updates["is_enabled"] = false
	}
	if notifyErr == nil && alert.AlertType == model.CryptoAlertTypeRange && alert.MinPrice != nil && alert.MaxPrice != nil {
		width := *alert.MaxPrice - *alert.MinPrice
		half := width / 2
		newMin := price - half
		newMax := price + half
		updates["min_price"] = newMin
		updates["max_price"] = newMax
		s.logger.Info("币价提醒: 区间规则 %d 动态调整为 [%f,%f]", alert.ID, newMin, newMax)
	}
	if err := s.db.Model(&model.CryptoPriceAlert{}).Where("id = ?", alert.ID).Updates(updates).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	if notifyErr != nil {
		return notifyErr
	}
	return nil
}

func (s *CryptoAlertService) matchesCondition(alert *model.CryptoPriceAlert, price float64) bool {
	switch alert.ConditionType {
	case model.CryptoAlertConditionGTE:
		if price < alert.TargetPrice {
			return false
		}
	case model.CryptoAlertConditionLTE:
		if price > alert.TargetPrice {
			return false
		}
	default:
		return false
	}
	return true
}

func (s *CryptoAlertService) matchesMovementCondition(alert *model.CryptoPriceAlert, currentPrice float64) (bool, float64) {
	if alert.WindowMinutes == nil || alert.MovementPercent == nil {
		return false, 0
	}
	pctTotal, latestPrice, _, minPrice, maxPrice, ok := s.snapshotStore.GetMovementPctInWindow(alert.Symbol(), alert.BaseCurrency(), *alert.WindowMinutes)
	if !ok {
		return false, 0
	}
	// 根据方向计算实际对比百分比
	var pctCompare float64
	switch alert.MovementDirection {
	case "up":
		if latestPrice <= minPrice {
			return false, 0
		}
		pctCompare = (latestPrice - minPrice) / minPrice * 100
	case "down":
		if latestPrice >= maxPrice {
			return false, 0
		}
		pctCompare = (maxPrice - latestPrice) / maxPrice * 100
	default:
		// 不限：用全区间波幅
		pctCompare = pctTotal
	}
	pctCompare = math.Round(pctCompare*10) / 10
	threshold := *alert.MovementPercent
	if pctCompare >= threshold {
		return true, currentPrice
	}
	return false, 0
}

func (s *CryptoAlertService) isAlertActive(alert *model.CryptoPriceAlert, now time.Time) bool {
	if alert.CooldownMinutes <= 0 {
		return true
	}
	if alert.StartFromAt == nil {
		return true
	}
	return !now.Before(*alert.StartFromAt)
}

func formatPriceMsg(p float64) string {
	return strconv.FormatFloat(p, 'f', -1, 64)
}

func (s *CryptoAlertService) buildNotificationMessage(alert *model.CryptoPriceAlert, price float64, now time.Time) string {
	var message string
	timeStr := now.Format("01-02 15:04")
	if alert.AlertType == model.CryptoAlertTypeMovement {
		threshold := 0.0
		window := 0
		if alert.MovementPercent != nil {
			threshold = *alert.MovementPercent
		}
		if alert.WindowMinutes != nil {
			window = *alert.WindowMinutes
		}
		pctTotal, latestPrice, earliestPrice, minPrice, maxPrice, ok := s.snapshotStore.GetMovementPctInWindow(alert.Symbol(), alert.BaseCurrency(), window)
		if ok {
			// 方向标签和对应百分比
			direction := ""
			var pctDisplay float64
			switch alert.MovementDirection {
			case "up":
				direction = "涨"
				pctDisplay = (latestPrice - minPrice) / minPrice * 100
			case "down":
				direction = "跌"
				pctDisplay = (maxPrice - latestPrice) / maxPrice * 100
			default:
				if latestPrice < earliestPrice {
					direction = "跌"
				} else {
					direction = "涨"
				}
				pctDisplay = pctTotal
			}
			pctDisplay = math.Round(pctDisplay*10) / 10
			message = fmt.Sprintf("[异动] %s/%s %s %.1f%%≥%.1f%%（%d分钟）\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(),
				direction, pctDisplay, threshold, window,
				formatPriceMsg(price), alert.BaseCurrency(),
				timeStr,
			)
		} else {
			message = fmt.Sprintf("[异动] %s/%s ≥%.1f%%（%d分钟）\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(),
				threshold, window,
				formatPriceMsg(price), alert.BaseCurrency(),
				timeStr,
			)
		}
	} else if alert.AlertType == model.CryptoAlertTypeConsecutiveUp {
		periods := 2
		if alert.ConsecutivePeriods != nil { periods = *alert.ConsecutivePeriods }
		message = fmt.Sprintf("[连涨] %s/%s 连续%d个周期上涨\n当前: %s %s  |  触发: %s",
			alert.Symbol(), alert.BaseCurrency(), periods,
			formatPriceMsg(price), alert.BaseCurrency(), timeStr,
		)
	} else if alert.AlertType == model.CryptoAlertTypeConsecutiveDown {
		periods := 2
		if alert.ConsecutivePeriods != nil { periods = *alert.ConsecutivePeriods }
		message = fmt.Sprintf("[连跌] %s/%s 连续%d个周期下跌\n当前: %s %s  |  触发: %s",
			alert.Symbol(), alert.BaseCurrency(), periods,
			formatPriceMsg(price), alert.BaseCurrency(), timeStr,
		)
	} else if alert.AlertType == model.CryptoAlertTypeBounce {
		down := 3; up := 1
		if alert.ConsecutivePeriods != nil { down = *alert.ConsecutivePeriods }
		if alert.ReversalPeriods != nil { up = *alert.ReversalPeriods }
		message = fmt.Sprintf("[触底反弹] %s/%s 连跌%d后反弹%d周期\n当前: %s %s  |  触发: %s",
			alert.Symbol(), alert.BaseCurrency(), down, up,
			formatPriceMsg(price), alert.BaseCurrency(), timeStr,
		)
	} else if alert.AlertType == model.CryptoAlertTypePeakDrop {
		up := 3; down := 1
		if alert.ConsecutivePeriods != nil { up = *alert.ConsecutivePeriods }
		if alert.ReversalPeriods != nil { down = *alert.ReversalPeriods }
		message = fmt.Sprintf("[冲高回落] %s/%s 连涨%d后回落%d周期\n当前: %s %s  |  触发: %s",
			alert.Symbol(), alert.BaseCurrency(), up, down,
			formatPriceMsg(price), alert.BaseCurrency(), timeStr,
		)
	} else if alert.AlertType == model.CryptoAlertTypeNewHigh {
		hours := 24
		if alert.WindowHours != nil { hours = *alert.WindowHours }
		_, _, _, minPrice, _, ok := s.snapshotStore.GetMovementPctInWindow(alert.Symbol(), alert.BaseCurrency(), hours*60)
		if ok && minPrice > 0 && price > minPrice {
			pct := math.Round((price-minPrice)/minPrice*100*10) / 10
			message = fmt.Sprintf("[新高] %s/%s %d小时内创出新高 涨幅%.1f%%\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(), hours, pct,
				formatPriceMsg(price), alert.BaseCurrency(), timeStr,
			)
		} else {
			message = fmt.Sprintf("[新高] %s/%s %d小时内创出新高\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(), hours,
				formatPriceMsg(price), alert.BaseCurrency(), timeStr,
			)
		}
	} else if alert.AlertType == model.CryptoAlertTypeNewLow {
		hours := 24
		if alert.WindowHours != nil { hours = *alert.WindowHours }
		_, _, _, _, maxPrice, ok := s.snapshotStore.GetMovementPctInWindow(alert.Symbol(), alert.BaseCurrency(), hours*60)
		if ok && maxPrice > 0 && price < maxPrice {
			pct := math.Round((maxPrice-price)/maxPrice*100*10) / 10
			message = fmt.Sprintf("[新低] %s/%s %d小时内创出新低 跌幅%.1f%%\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(), hours, pct,
				formatPriceMsg(price), alert.BaseCurrency(), timeStr,
			)
		} else {
			message = fmt.Sprintf("[新低] %s/%s %d小时内创出新低\n当前: %s %s  |  触发: %s",
				alert.Symbol(), alert.BaseCurrency(), hours,
				formatPriceMsg(price), alert.BaseCurrency(), timeStr,
			)
		}
	} else if alert.AlertType == model.CryptoAlertTypeRange {
		minP := "?"
		maxP := "?"
		if alert.MinPrice != nil { minP = formatPriceMsg(*alert.MinPrice) }
		if alert.MaxPrice != nil { maxP = formatPriceMsg(*alert.MaxPrice) }
		direction := "触及"
		if alert.MinPrice != nil && price < *alert.MinPrice {
			direction = "跌破下限"
		} else if alert.MaxPrice != nil && price > *alert.MaxPrice {
			direction = "涨破上限"
		}
		message = fmt.Sprintf("[区间提醒] %s/%s %s\n当前: %s %s  |  区间: [%s, %s]\n触发: %s",
			alert.Symbol(), alert.BaseCurrency(), direction,
			formatPriceMsg(price), alert.BaseCurrency(),
			minP, maxP,
			timeStr,
		)
	} else {
		conditionText := ">="
		if alert.ConditionType == model.CryptoAlertConditionLTE {
			conditionText = "<="
		}
		message = fmt.Sprintf("[提醒] %s/%s %s %s  当前: %s  达到条件\n触发: %s",
			alert.Symbol(), alert.BaseCurrency(),
			conditionText, formatPriceMsg(alert.TargetPrice),
			formatPriceMsg(price),
			timeStr,
		)
	}
	if alert.Remark != nil && strings.TrimSpace(*alert.Remark) != "" {
		message += "\n备注：" + strings.TrimSpace(*alert.Remark)
	}
	return message
}

func (s *CryptoAlertService) AnalyzeKlines(userID uint64, req *model.KlineAnalysisRequest) (*model.KlineAnalysisResponse, error) {
	client := s.aiModelService.GetDefaultClient(s.aiClient)
	if client == nil {
		return nil, errors.NewValidationError("AI 服务未配置，请先在环境变量或管理后台配置 AI 模型")
	}

	var rsiStr string
	if req.RSI6 != nil || req.RSI14 != nil {
		rsiStr = "\n"
		if req.RSI6 != nil {
			rsiStr += fmt.Sprintf("RSI(6): %.2f", *req.RSI6)
		}
		if req.RSI14 != nil {
			if req.RSI6 != nil {
				rsiStr += " / "
			}
			rsiStr += fmt.Sprintf("RSI(14): %.2f", *req.RSI14)
		}
	}

	parts := make([]string, 0, len(req.Klines))
	for _, k := range req.Klines {
		parts = append(parts, fmt.Sprintf("O:%.4f H:%.4f L:%.4f C:%.4f V:%.0f",
			k.Open, k.High, k.Low, k.Close, k.Volume))
	}

	systemPrompt := "你是一个专业的加密货币技术分析师。请根据提供的K线数据分析市场走势，给出简洁的技术判断。"

	userPrompt := fmt.Sprintf("分析 %s/%s %s K线数据：%s\n\n%s\n\n请判断当前走势（上涨/下跌/震荡）、关键技术位、短期操作建议。用中文回答，简洁专业，不超过200字。",
		req.Symbol, req.BaseCurrency, req.Interval,
		rsiStr,
		strings.Join(parts, "\n"),
	)

	// Append buy price info if provided
	if req.BuyPrice != nil && *req.BuyPrice > 0 {
		buyInfo := fmt.Sprintf("\n买入成本: %.4f %s", *req.BuyPrice, req.BaseCurrency)
		lastKline := req.Klines[len(req.Klines)-1]
		pnl := (lastKline.Close - *req.BuyPrice) / *req.BuyPrice * 100
		sign := "+"
		if pnl < 0 {
			sign = ""
		}
		buyInfo += fmt.Sprintf("（当前盈亏: %s%.2f%%）", sign, pnl)
		userPrompt += buyInfo
	}

	analysis, err := client.GenerateText(systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	// Store analysis in chat_messages
	var asset model.CryptoAsset
	if err := s.db.Where("symbol = ? AND base_currency = ? AND deleted_at IS NULL",
		req.Symbol, req.BaseCurrency).First(&asset).Error; err == nil {

		var msgID uint64
		msgCreatedAt := time.Now()
		txErr := s.db.Transaction(func(tx *gorm.DB) error {
			var maxSeq int
			if err := tx.Model(&model.ChatMessage{}).
				Where("chat_type = ? AND parent_id = ?", model.ChatTypeCryptoAnalysis, asset.ID).
				Select("COALESCE(MAX(sequence), 0)").Scan(&maxSeq).Error; err != nil {
				return err
			}
			msg := model.ChatMessage{
				UserID:    userID,
				ChatType:  model.ChatTypeCryptoAnalysis,
				ParentID:  asset.ID,
				Role:      "assistant",
				Content:   analysis,
				Sequence:  maxSeq + 1,
				CreatedAt: msgCreatedAt,
			}
			if err := tx.Create(&msg).Error; err != nil {
				return err
			}
			msgID = msg.ID
			return nil
		})
		if txErr == nil {
			return &model.KlineAnalysisResponse{
				ID:        msgID,
				Analysis:  analysis,
				CreatedAt: msgCreatedAt.Format("2006-01-02 15:04:05"),
			}, nil
		}
	}

	return &model.KlineAnalysisResponse{Analysis: analysis}, nil
}

func (s *CryptoAlertService) ListKlineAnalyses(symbol, baseCurrency string) ([]model.ChatMessage, error) {
	var asset model.CryptoAsset
	if err := s.db.Where("symbol = ? AND base_currency = ? AND deleted_at IS NULL",
		symbol, baseCurrency).First(&asset).Error; err != nil {
		return nil, nil
	}
	var messages []model.ChatMessage
	if err := s.db.Where("chat_type = ? AND parent_id = ?", model.ChatTypeCryptoAnalysis, asset.ID).
		Order("created_at DESC").Find(&messages).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return messages, nil
}
