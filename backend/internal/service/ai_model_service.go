package service

import (
	"crypto-api/internal/errors"
	"crypto-api/internal/model"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type AIModelService struct {
	db *gorm.DB
}

func NewAIModelService(db *gorm.DB) *AIModelService {
	return &AIModelService{db: db}
}

func maskAPIKey(key string) string {
	if len(key) <= 4 {
		return "****"
	}
	return "***" + key[len(key)-4:]
}

func (s *AIModelService) List() ([]model.AIModelConfigResponse, error) {
	var configs []model.AIModelConfig
	if err := s.db.Order("sort_order ASC, id ASC").Find(&configs).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	resp := make([]model.AIModelConfigResponse, len(configs))
	for i, cfg := range configs {
		resp[i] = toResponse(cfg)
		resp[i].APIKey = maskAPIKey(cfg.APIKey)
	}
	return resp, nil
}

func (s *AIModelService) Create(req *model.CreateAIModelRequest) (*model.AIModelConfigResponse, error) {
	cfg := &model.AIModelConfig{
		Name:    req.Name,
		BaseURL: strings.TrimRight(req.BaseURL, "/"),
		APIKey:  req.APIKey,
		Model:   req.Model,
	}
	var count int64
	s.db.Model(&model.AIModelConfig{}).Count(&count)
	if count == 0 {
		cfg.IsDefault = true
	}
	if err := s.db.Create(cfg).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	resp := toResponse(*cfg)
	return &resp, nil
}

func (s *AIModelService) Update(id uint64, req *model.UpdateAIModelRequest) (*model.AIModelConfigResponse, error) {
	var cfg model.AIModelConfig
	if err := s.db.First(&cfg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("模型配置不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	updates := map[string]interface{}{
		"name":     req.Name,
		"base_url": strings.TrimRight(req.BaseURL, "/"),
		"model":    req.Model,
	}
	if req.APIKey != "" {
		updates["api_key"] = req.APIKey
	}
	if err := s.db.Model(&cfg).Updates(updates).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	s.db.First(&cfg, id)
	resp := toResponse(cfg)
	return &resp, nil
}

func (s *AIModelService) Delete(id uint64) error {
	var cfg model.AIModelConfig
	if err := s.db.First(&cfg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewNotFoundError("模型配置不存在")
		}
		return errors.NewDatabaseError(err)
	}
	if err := s.db.Delete(&cfg).Error; err != nil {
		return errors.NewDatabaseError(err)
	}
	if cfg.IsDefault {
		var first model.AIModelConfig
		if err := s.db.Unscoped().Order("sort_order ASC, id ASC").First(&first).Error; err == nil {
			s.db.Model(&first).Update("is_default", true)
		}
	}
	return nil
}

func (s *AIModelService) Duplicate(id uint64) (*model.AIModelConfigResponse, error) {
	var cfg model.AIModelConfig
	if err := s.db.First(&cfg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("模型配置不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	dup := &model.AIModelConfig{
		Name:      cfg.Name,
		BaseURL:   cfg.BaseURL,
		APIKey:    cfg.APIKey,
		Model:     cfg.Model,
		SortOrder: cfg.SortOrder + 1,
	}
	if err := s.db.Create(dup).Error; err != nil {
		return nil, errors.NewDatabaseError(err)
	}
	resp := toResponse(*dup)
	return &resp, nil
}

func (s *AIModelService) Select(id uint64) (*model.AIModelConfigResponse, error) {
	var cfg model.AIModelConfig
	if err := s.db.First(&cfg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.NewNotFoundError("模型配置不存在")
		}
		return nil, errors.NewDatabaseError(err)
	}
	txErr := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AIModelConfig{}).Where("is_default = true").Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&cfg).Update("is_default", true).Error
	})
	if txErr != nil {
		return nil, errors.NewDatabaseError(txErr)
	}
	cfg.IsDefault = true
	resp := toResponse(cfg)
	return &resp, nil
}

func toResponse(cfg model.AIModelConfig) model.AIModelConfigResponse {
	return model.AIModelConfigResponse{
		ID:          cfg.ID,
		Name:        cfg.Name,
		BaseURL:     cfg.BaseURL,
		APIKey:      cfg.APIKey,
		Model:       cfg.Model,
		IsDefault:   cfg.IsDefault,
		SortOrder:   cfg.SortOrder,
		TotalTokens: cfg.TotalTokens,
		CreatedAt:   cfg.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   cfg.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *AIModelService) GetDefaultClient(envClient *AIClient) *AIClient {
	var cfg model.AIModelConfig
	if err := s.db.Where("is_default = true").First(&cfg).Error; err != nil {
		return envClient
	}
	client := NewAIClientWithConfig(cfg.BaseURL, cfg.APIKey, cfg.Model)
	client.EnableTokenTracking(cfg.ID, func(configID uint64, tokens int) {
		if tokens <= 0 {
			return
		}
		s.db.Model(&model.AIModelConfig{}).Where("id", configID).
			UpdateColumn("total_tokens", gorm.Expr("total_tokens + ?", tokens))
	})
	return client
}

func (s *AIModelService) GetDefaultModel() string {
	var cfg model.AIModelConfig
	if err := s.db.Where("is_default = true").First(&cfg).Error; err != nil {
		return ""
	}
	return cfg.Model
}

func (s *AIModelService) Test(id uint64) error {
	var cfg model.AIModelConfig
	if err := s.db.First(&cfg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.NewNotFoundError("模型配置不存在")
		}
		return errors.NewDatabaseError(err)
	}
	client := NewAIClientWithConfig(cfg.BaseURL, cfg.APIKey, cfg.Model)
	_, err := client.GenerateText("你是一个测试助手", "请回复「连接正常」")
	if err != nil {
		msg := err.Error()
		if len(msg) > 120 {
			msg = msg[:120] + "..."
		}
		return errors.NewValidationError("连接失败: " + msg)
	}
	return nil
}

func (s *AIModelService) HasDefault() bool {
	var count int64
	s.db.Model(&model.AIModelConfig{}).Count(&count)
	return count > 0
}

func (s *AIModelService) SeedFromEnv(aiBaseURL, aiAPIKey, aiModel string) {
	var count int64
	s.db.Model(&model.AIModelConfig{}).Count(&count)
	if count > 0 {
		return
	}
	if aiBaseURL == "" || aiAPIKey == "" || aiModel == "" {
		return
	}
	cfg := &model.AIModelConfig{
		Name:      "默认模型 (环境变量)",
		BaseURL:   strings.TrimRight(aiBaseURL, "/"),
		APIKey:    aiAPIKey,
		Model:     aiModel,
		IsDefault: true,
	}
	if err := s.db.Create(cfg).Error; err != nil {
		fmt.Printf("seed ai model config: %v\n", err)
	}
}
