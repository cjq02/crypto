package model

import "time"

const (
	CryptoAlertConditionGTE = "gte"
	CryptoAlertConditionLTE = "lte"

	CryptoAlertRepeatOnce   = "once"
	CryptoAlertRepeatRepeat = "repeat"

	CryptoAlertChannelFeishuApp = "feishu_app"

	CryptoAlertNotifySuccess = "success"
	CryptoAlertNotifyFailed  = "failed"
	CryptoAlertNotifySkipped = "skipped"

	CryptoAlertTypeThreshold = "threshold"
	CryptoAlertTypeMovement  = "movement"
	CryptoAlertTypeConsecutiveUp = "consecutive_up"
	CryptoAlertTypeConsecutiveDown = "consecutive_down"
	CryptoAlertTypeBounce = "bounce"
	CryptoAlertTypePeakDrop = "peak_drop"
	CryptoAlertTypeNewHigh = "new_high"
	CryptoAlertTypeNewLow  = "new_low"
	CryptoAlertTypeRange   = "range"
)

type CryptoAsset struct {
	ID                  uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Symbol              string     `json:"symbol" gorm:"size:32;not null"`
	BaseCurrency        string     `json:"baseCurrency" gorm:"size:16;not null;default:'USDT'"`
	ExchangeName        string     `json:"exchangeName" gorm:"size:32;not null;default:'gate'"`
	DisplayName         *string    `json:"displayName,omitempty" gorm:"size:64"`
	BuyPrice            *float64   `json:"buyPrice,omitempty" gorm:"type:decimal(20,8)"`
	BuyTime             *time.Time `json:"buyTime,omitempty"`
	IsVisible           bool       `json:"isVisible" gorm:"not null;default:true"`
	NotifyEnabled       bool       `json:"notifyEnabled" gorm:"not null;default:true"`
	SortOrder           int        `json:"sortOrder" gorm:"not null;default:0"`
	IsPinned            bool       `json:"isPinned" gorm:"not null;default:false"`
	PollIntervalSeconds int        `json:"pollIntervalSeconds" gorm:"not null;default:60"`
	LastPrice           *float64   `json:"lastPrice,omitempty" gorm:"type:decimal(20,8)"`
	LastCheckedAt       *time.Time `json:"lastCheckedAt,omitempty"`
	LastPolledAt        *time.Time `json:"lastPolledAt,omitempty"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	DeletedAt           *time.Time `json:"-" gorm:"index"`
}

func (CryptoAsset) TableName() string { return "crypto_assets" }

type CryptoPriceAlert struct {
	ID                  uint64       `json:"id" gorm:"primaryKey;autoIncrement"`
	AlertType           string       `json:"alertType" gorm:"size:16;not null;default:'threshold'"`
	MovementPercent     *float64     `json:"movementPercent,omitempty" gorm:"type:decimal(6,2)"`
	MovementDirection   string       `json:"movementDirection" gorm:"size:8;not null;default:''"`
	WindowMinutes       *int         `json:"windowMinutes,omitempty"`
	ConsecutivePeriods  *int         `json:"consecutivePeriods,omitempty"`
	ReversalPeriods    *int         `json:"reversalPeriods,omitempty"`
	WindowHours         *int         `json:"windowHours,omitempty"`
	TriggerThreshold    *float64     `json:"triggerThreshold,omitempty" gorm:"type:decimal(6,2)"`
	UserID              uint64       `json:"userId" gorm:"not null;index"`
	AssetID             uint64       `json:"assetId" gorm:"not null;index"`
	Asset               *CryptoAsset `json:"asset,omitempty" gorm:"foreignKey:AssetID"`
	ConditionType       string       `json:"conditionType" gorm:"size:32;not null"`
	TargetPrice         float64      `json:"targetPrice" gorm:"type:decimal(20,8);not null"`
	MinPrice            *float64     `json:"minPrice,omitempty" gorm:"type:decimal(20,8)"`
	MaxPrice            *float64     `json:"maxPrice,omitempty" gorm:"type:decimal(20,8)"`
	RepeatMode          string       `json:"repeatMode" gorm:"size:16;not null;default:'once'"`
	CooldownMinutes     int          `json:"cooldownMinutes" gorm:"not null;default:10"`
	IsEnabled           bool         `json:"isEnabled" gorm:"not null;default:true;index:idx_crypto_price_alerts_user_enabled"`
	StartFromAt         *time.Time   `json:"startFromAt,omitempty"`
	NotificationChannel string       `json:"notificationChannel" gorm:"size:32;not null;default:'feishu_app'"`
	NotificationTarget  *string      `json:"notificationTarget,omitempty" gorm:"size:128"`
	Remark              *string      `json:"remark,omitempty" gorm:"size:255"`
	CreatedAt           time.Time    `json:"createdAt"`
	UpdatedAt           time.Time    `json:"updatedAt"`
	DeletedAt           *time.Time   `json:"-" gorm:"index"`
}

func (CryptoPriceAlert) TableName() string { return "crypto_price_alerts" }

func (a CryptoPriceAlert) Symbol() string {
	if a.Asset != nil {
		return a.Asset.Symbol
	}
	return ""
}

func (a CryptoPriceAlert) BaseCurrency() string {
	if a.Asset != nil {
		return a.Asset.BaseCurrency
	}
	return ""
}

func (a CryptoPriceAlert) ExchangeName() string {
	if a.Asset != nil {
		return a.Asset.ExchangeName
	}
	return ""
}

type CryptoPriceAlertLog struct {
	ID               uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	AlertID          uint64    `json:"alertId" gorm:"not null;index"`
	UserID           uint64    `json:"userId" gorm:"not null;index"`
	Symbol           string    `json:"symbol" gorm:"size:32;not null"`
	BaseCurrency     string    `json:"baseCurrency" gorm:"size:16;not null;default:'USDT'"`
	TriggerPrice     float64   `json:"triggerPrice" gorm:"type:decimal(20,8);not null"`
	TargetPrice      float64   `json:"targetPrice" gorm:"type:decimal(20,8);not null"`
	ConditionType    string    `json:"conditionType" gorm:"size:32;not null"`
	NotifyStatus     string    `json:"notifyStatus" gorm:"size:32;not null;default:'success'"`
	NotifyError      *string   `json:"notifyError,omitempty" gorm:"size:512"`
	NotificationBody *string   `json:"notificationBody,omitempty" gorm:"type:text"`
	TriggeredAt      time.Time `json:"triggeredAt"`
	CreatedAt        time.Time `json:"createdAt"`
}

func (CryptoPriceAlertLog) TableName() string { return "crypto_price_alert_logs" }

type CreateCryptoPriceAlertRequest struct {
	AlertType           string   `json:"alertType" binding:"omitempty,oneof=threshold movement consecutive_up consecutive_down bounce peak_drop new_high new_low range"`
	MovementPercent     *float64 `json:"movementPercent,omitempty" binding:"omitempty,gt=0,lte=100"`
	MovementDirection   string   `json:"movementDirection" binding:"omitempty,oneof=up down"`
	WindowMinutes       *int     `json:"windowMinutes,omitempty" binding:"omitempty,gte=1,lte=1440"`
	ConsecutivePeriods  *int     `json:"consecutivePeriods,omitempty" binding:"omitempty,gte=2,lte=100"`
	ReversalPeriods     *int     `json:"reversalPeriods,omitempty" binding:"omitempty,gte=1,lte=100"`
	WindowHours         *int     `json:"windowHours,omitempty" binding:"omitempty,gte=1,lte=24"`
	Symbol              string   `json:"symbol" binding:"required,max=32"`
	BaseCurrency        string   `json:"baseCurrency" binding:"omitempty,max=16"`
	PollIntervalSeconds int      `json:"pollIntervalSeconds" binding:"omitempty,gte=10,lte=86400"`
	ConditionType       string   `json:"conditionType" binding:"omitempty,oneof=gte lte range"`
	TargetPrice         float64  `json:"targetPrice" binding:"omitempty,gt=0"`
	MinPrice            *float64 `json:"minPrice,omitempty" binding:"omitempty,gt=0"`
	MaxPrice            *float64 `json:"maxPrice,omitempty" binding:"omitempty,gt=0"`
	RepeatMode          string   `json:"repeatMode" binding:"omitempty,oneof=once repeat"`
	CooldownMinutes     int      `json:"cooldownMinutes" binding:"omitempty,gte=0,lte=10080"`
	NotificationChannel string   `json:"notificationChannel" binding:"omitempty,oneof=feishu_app"`
	NotificationTarget  *string  `json:"notificationTarget,omitempty" binding:"omitempty,max=128"`
	Remark              *string  `json:"remark,omitempty" binding:"omitempty,max=255"`
}

type UpdateCryptoPriceAlertRequest struct {
	AlertType           string   `json:"alertType" binding:"omitempty,oneof=threshold movement consecutive_up consecutive_down bounce peak_drop new_high new_low range"`
	MovementPercent     *float64 `json:"movementPercent,omitempty" binding:"omitempty,gt=0,lte=100"`
	MovementDirection   string   `json:"movementDirection" binding:"omitempty,oneof=up down"`
	WindowMinutes       *int     `json:"windowMinutes,omitempty" binding:"omitempty,gte=1,lte=1440"`
	ConsecutivePeriods  *int     `json:"consecutivePeriods,omitempty" binding:"omitempty,gte=2,lte=100"`
	ReversalPeriods     *int     `json:"reversalPeriods,omitempty" binding:"omitempty,gte=1,lte=100"`
	WindowHours         *int     `json:"windowHours,omitempty" binding:"omitempty,gte=1,lte=24"`
	Symbol              string   `json:"symbol" binding:"required,max=32"`
	BaseCurrency        string   `json:"baseCurrency" binding:"omitempty,max=16"`
	PollIntervalSeconds int      `json:"pollIntervalSeconds" binding:"omitempty,gte=10,lte=86400"`
	ConditionType       string   `json:"conditionType" binding:"omitempty,oneof=gte lte range"`
	TargetPrice         float64  `json:"targetPrice" binding:"omitempty,gt=0"`
	MinPrice            *float64 `json:"minPrice,omitempty" binding:"omitempty,gt=0"`
	MaxPrice            *float64 `json:"maxPrice,omitempty" binding:"omitempty,gt=0"`
	RepeatMode          string   `json:"repeatMode" binding:"required,oneof=once repeat"`
	CooldownMinutes     int      `json:"cooldownMinutes" binding:"gte=0,lte=10080"`
	NotificationChannel string   `json:"notificationChannel" binding:"required,oneof=feishu_app"`
	NotificationTarget  *string  `json:"notificationTarget,omitempty" binding:"omitempty,max=128"`
	Remark              *string  `json:"remark,omitempty" binding:"omitempty,max=255"`
}

type CryptoPriceAlertGroup struct {
	Asset         *CryptoAsset        `json:"asset,omitempty"`
	Symbol        string             `json:"symbol"`
	BaseCurrency  string             `json:"baseCurrency"`
	Alerts        []CryptoPriceAlert `json:"alerts"`
	PriceChanges  []PriceChangeItem  `json:"priceChanges,omitempty"`
	Streak        *StreakInfo        `json:"streak,omitempty"`
}

type StreakInfo struct {
	Up   int `json:"up"`
	Down int `json:"down"`
}

type PriceChangeItem struct {
	WindowMinutes int     `json:"windowMinutes"`
	Pct           float64 `json:"pct"`
}

type UpdateCryptoPriceAlertEnabledRequest struct {
	IsEnabled bool `json:"isEnabled"`
}

type UpdateCryptoAssetRequest struct {
	Symbol              string  `json:"symbol" binding:"required,max=32"`
	BaseCurrency        string  `json:"baseCurrency" binding:"omitempty,max=16"`
	PollIntervalSeconds int     `json:"pollIntervalSeconds" binding:"omitempty,gte=10,lte=86400"`
	ExchangeName        string  `json:"exchangeName" binding:"omitempty,max=32"`
	DisplayName         *string  `json:"displayName,omitempty" binding:"omitempty,max=64"`
	BuyPrice            *float64   `json:"buyPrice,omitempty" binding:"omitempty,gte=0"`
	BuyTime             *time.Time `json:"buyTime,omitempty"`
	IsVisible           *bool      `json:"isVisible,omitempty"`
	NotifyEnabled       *bool   `json:"notifyEnabled,omitempty"`
	IsPinned            *bool   `json:"isPinned,omitempty"`
	SortOrder           *int    `json:"sortOrder,omitempty"`
}

type CopyCryptoAssetRequest struct {
	Symbol       string `json:"symbol" binding:"required,max=32"`
	BaseCurrency string `json:"baseCurrency" binding:"omitempty,max=16"`
}

type ReorderAssetsRequest struct {
	AssetIDs []uint64 `json:"assetIds" binding:"required,min=1"`
}

type NotifyAllAssetsRequest struct {
	NotifyEnabled bool `json:"notifyEnabled"`
}

type KlinePoint struct {
	Timestamp int64   `json:"timestamp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}

type KlineResponse struct {
	Klines []KlinePoint `json:"klines"`
	RSI6   *float64     `json:"rsi6,omitempty"`
	RSI14  *float64     `json:"rsi14,omitempty"`
}

type KlineAnalysisRequest struct {
	Symbol       string       `json:"symbol" binding:"required"`
	BaseCurrency string       `json:"baseCurrency" binding:"required"`
	Interval     string       `json:"interval" binding:"required"`
	Klines       []KlinePoint `json:"klines" binding:"required,min=1"`
	RSI6         *float64     `json:"rsi6,omitempty"`
	RSI14        *float64     `json:"rsi14,omitempty"`
	BuyPrice     *float64     `json:"buyPrice,omitempty"`
}

type KlineAnalysisResponse struct {
	ID        uint64 `json:"id"`
	Analysis  string `json:"analysis"`
	CreatedAt string `json:"createdAt"`
}
