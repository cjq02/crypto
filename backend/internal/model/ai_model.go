package model

import "time"

type AIModelConfig struct {
	ID          uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	BaseURL     string    `json:"baseUrl" gorm:"size:500;not null"`
	APIKey      string    `json:"apiKey,omitempty" gorm:"size:500;not null"`
	Model       string    `json:"model" gorm:"size:100;not null"`
	IsDefault   bool      `json:"isDefault" gorm:"default:false"`
	SortOrder   int       `json:"sortOrder" gorm:"default:0"`
	TotalTokens uint64    `json:"totalTokens" gorm:"default:0"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (AIModelConfig) TableName() string { return "ai_model_configs" }

type CreateAIModelRequest struct {
	Name    string `json:"name" binding:"required,max=100"`
	BaseURL string `json:"baseUrl" binding:"required,max=500"`
	APIKey  string `json:"apiKey" binding:"required,max=500"`
	Model   string `json:"model" binding:"required,max=100"`
}

type UpdateAIModelRequest struct {
	Name    string `json:"name" binding:"required,max=100"`
	BaseURL string `json:"baseUrl" binding:"required,max=500"`
	APIKey  string `json:"apiKey,omitempty" binding:"max=500"`
	Model   string `json:"model" binding:"required,max=100"`
}

type AIModelConfigResponse struct {
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	BaseURL     string `json:"baseUrl"`
	APIKey      string `json:"apiKey"`
	Model       string `json:"model"`
	IsDefault   bool   `json:"isDefault"`
	SortOrder   int    `json:"sortOrder"`
	TotalTokens uint64 `json:"totalTokens"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}
