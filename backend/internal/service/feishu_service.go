package service

import (
	"bytes"
	"crypto-api/internal/config"
	"crypto-api/internal/errors"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type FeishuService struct {
	cfg         *config.FeishuConfig
	client      *http.Client
	tokenMu     sync.Mutex
	token       string
	tokenExpire time.Time
}

type feishuTenantAccessTokenRequest struct {
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
}

type feishuTenantAccessTokenResponse struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
}

type feishuSendMessageRequest struct {
	ReceiveID string `json:"receive_id"`
	MsgType   string `json:"msg_type"`
	Content   string `json:"content"`
}

type feishuSendMessageResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func NewFeishuService(cfg *config.FeishuConfig) *FeishuService {
	return &FeishuService{
		cfg:    cfg,
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func (s *FeishuService) ResolveTarget(target *string) string {
	if target != nil && strings.TrimSpace(*target) != "" {
		return strings.TrimSpace(*target)
	}
	return s.cfg.DefaultUserID
}

// IsPushEnabled 暴露 FEISHU_ENABLE_PUSH 开关状态
func (s *FeishuService) IsPushEnabled() bool {
	return s.cfg.PushEnabled
}

func (s *FeishuService) SendTextMessage(target string, content string) error {
	if !s.cfg.PushEnabled {
		return nil
	}
	if !s.cfg.Enabled() {
		return errors.NewValidationError("飞书配置未完成")
	}
	if strings.TrimSpace(target) == "" {
		return errors.NewValidationError("飞书接收人不能为空")
	}

	token, err := s.getTenantAccessToken()
	if err != nil {
		return err
	}

	contentJSON, err := json.Marshal(map[string]string{"text": content})
	if err != nil {
		return errors.NewInternalError("飞书消息编码失败", err)
	}

	payload, err := json.Marshal(feishuSendMessageRequest{
		ReceiveID: target,
		MsgType:   "text",
		Content:   string(contentJSON),
	})
	if err != nil {
		return errors.NewInternalError("飞书请求编码失败", err)
	}

	endpoint := fmt.Sprintf("%s/open-apis/im/v1/messages?receive_id_type=%s", s.cfg.BaseURL, url.QueryEscape(s.cfg.ReceiveIDType))
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return errors.NewInternalError("飞书请求创建失败", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := s.client.Do(req)
	if err != nil {
		return errors.NewInternalError("飞书消息发送失败", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= http.StatusBadRequest {
		return errors.NewInternalError("飞书消息发送失败", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body)))
	}

	var result feishuSendMessageResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return errors.NewInternalError("飞书响应解析失败", err)
	}
	if result.Code != 0 {
		return errors.NewValidationError("飞书消息发送失败: " + strings.TrimSpace(result.Msg))
	}
	return nil
}

func (s *FeishuService) getTenantAccessToken() (string, error) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()

	if s.token != "" && time.Now().Before(s.tokenExpire) {
		return s.token, nil
	}

	payload, err := json.Marshal(feishuTenantAccessTokenRequest{
		AppID:     s.cfg.AppID,
		AppSecret: s.cfg.AppSecret,
	})
	if err != nil {
		return "", errors.NewInternalError("飞书凭证编码失败", err)
	}

	endpoint := s.cfg.BaseURL + "/open-apis/auth/v3/tenant_access_token/internal"
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", errors.NewInternalError("飞书凭证请求创建失败", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", errors.NewInternalError("飞书凭证请求失败", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= http.StatusBadRequest {
		return "", errors.NewInternalError("飞书凭证获取失败", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body)))
	}

	var result feishuTenantAccessTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", errors.NewInternalError("飞书凭证响应解析失败", err)
	}
	if result.Code != 0 || strings.TrimSpace(result.TenantAccessToken) == "" {
		return "", errors.NewValidationError("飞书凭证获取失败: " + strings.TrimSpace(result.Msg))
	}

	s.token = result.TenantAccessToken
	expireSeconds := result.Expire
	if expireSeconds <= 120 {
		expireSeconds = 120
	}
	s.tokenExpire = time.Now().Add(time.Duration(expireSeconds-60) * time.Second)
	return s.token, nil
}
