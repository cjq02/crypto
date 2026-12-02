package service

import (
	"crypto-api/internal/errors"
	"crypto-api/internal/model"

	"gorm.io/gorm"
)

type SystemConfigService struct {
	db *gorm.DB
}

func NewSystemConfigService(db *gorm.DB) *SystemConfigService {
	return &SystemConfigService{db: db}
}

func (s *SystemConfigService) Get(key string) (*model.SystemConfig, error) {
	var cfg model.SystemConfig
	if err := s.db.Where("config_key = ?", key).First(&cfg).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("配置不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	return &cfg, nil
}

func (s *SystemConfigService) Set(key string, value string) error {
	result := s.db.Model(&model.SystemConfig{}).Where("config_key = ?", key).Update("config_value", value)
	if result.Error != nil {
		return errors.NewDatabaseError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.NewNotFoundError("配置不存在")
	}
	return nil
}

func (s *SystemConfigService) IsCryptoFeishuNotifyEnabled() bool {
	cfg, err := s.Get(model.ConfigKeyCryptoFeishuNotify)
	if err != nil {
		return true
	}
	return cfg.ConfigValue == "1"
}

func (s *SystemConfigService) EnsureDefaults() error {
	defaults := []model.SystemConfig{
		{ConfigKey: model.ConfigKeyCryptoFeishuNotify, ConfigValue: "1"},
		{ConfigKey: "crypto_default_poll_seconds", ConfigValue: "60"},
		{ConfigKey: "crypto_snapshot_window_minutes", ConfigValue: "1440"},
	}
	for _, cfg := range defaults {
		var count int64
		if err := s.db.Model(&model.SystemConfig{}).Where("config_key = ?", cfg.ConfigKey).Count(&count).Error; err != nil {
			return errors.NewDatabaseError(err)
		}
		if count == 0 {
			if err := s.db.Create(&cfg).Error; err != nil {
				return errors.NewDatabaseError(err)
			}
		}
	}
	return nil
}

func (s *SystemConfigService) List() ([]model.SystemConfig, error) {
	var configs []model.SystemConfig
	if err := s.db.Find(&configs).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	return configs, nil
}
