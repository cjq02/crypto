package config

import "strconv"

type AIConfig struct {
	BaseURL        string
	APIKey         string
	Model          string
	TimeoutSeconds int
}

func NewAIConfig() *AIConfig {
	timeout, err := strconv.Atoi(getEnv("AI_TIMEOUT_SECONDS", "300"))
	if err != nil || timeout <= 0 {
		timeout = 20
	}

	return &AIConfig{
		BaseURL:        getEnv("AI_BASE_URL", ""),
		APIKey:         getEnv("AI_API_KEY", ""),
		Model:          getEnv("AI_MODEL", ""),
		TimeoutSeconds: timeout,
	}
}

func (c *AIConfig) Enabled() bool {
	return c.BaseURL != "" && c.APIKey != "" && c.Model != ""
}
