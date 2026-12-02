package config

import "strings"

type FeishuConfig struct {
	AppID         string
	AppSecret     string
	DefaultUserID string
	ReceiveIDType string
	BaseURL       string
	PushEnabled   bool
}

func NewFeishuConfig() *FeishuConfig {
	receiveIDType := strings.TrimSpace(getEnv("FEISHU_RECEIVE_ID_TYPE", "open_id"))
	if receiveIDType == "" {
		receiveIDType = "open_id"
	}
	pushEnabled := true
	if v := strings.TrimSpace(getEnv("FEISHU_ENABLE_PUSH", "true")); v == "false" || v == "0" {
		pushEnabled = false
	}
	return &FeishuConfig{
		AppID:         strings.TrimSpace(getEnv("FEISHU_APP_ID", "")),
		AppSecret:     strings.TrimSpace(getEnv("FEISHU_APP_SECRET", "")),
		DefaultUserID: strings.TrimSpace(getEnv("FEISHU_NOTIFY_USER_ID", "")),
		ReceiveIDType: receiveIDType,
		BaseURL:       strings.TrimRight(getEnv("FEISHU_BASE_URL", "https://open.feishu.cn"), "/"),
		PushEnabled:   pushEnabled,
	}
}

func (c *FeishuConfig) Enabled() bool {
	return c.AppID != "" && c.AppSecret != ""
}
