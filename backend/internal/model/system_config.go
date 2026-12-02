package model

import "time"

type SystemConfig struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	ConfigKey   string    `json:"configKey" gorm:"column:config_key;size:64;not null;unique"`
	ConfigValue string    `json:"configValue" gorm:"column:config_value;size:255;not null;default:''"`
	Description *string   `json:"description,omitempty" gorm:"column:description;size:255"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (SystemConfig) TableName() string { return "system_configs" }

const (
	ConfigKeyCryptoFeishuNotify      = "crypto_feishu_notify"
	ConfigKeyTodayDigestFeishuNotify = "today_digest_feishu_notify"
)

type SystemConfigUpdateRequest struct {
	ConfigValue string `json:"configValue" binding:"required"`
}
