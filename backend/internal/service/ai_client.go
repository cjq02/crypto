package service

import (
	"bufio"
	"bytes"
	"crypto-api/internal/config"
	"crypto-api/internal/errors"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type AIClient struct {
	baseURL    string
	apiKey     string
	model      string
	client     *http.Client
	configID   uint64
	reportFunc func(configID uint64, tokens int)
	sessionID  string
}

func newSessionID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("cjq-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func (c *AIClient) applyHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "cjq-keeper/1.0")
	if strings.Contains(c.baseURL, "opencode.ai") && c.sessionID != "" {
		req.Header.Set("x-opencode-session", c.sessionID)
	}
}

func (c *AIClient) EnableTokenTracking(configID uint64, reportFn func(uint64, int)) {
	c.configID = configID
	c.reportFunc = reportFn
}

func (c *AIClient) reportTokens(tokens int) {
	if c.configID > 0 && c.reportFunc != nil {
		c.reportFunc(c.configID, tokens)
	}
}

type aiChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiChatRequest struct {
	Model       string          `json:"model"`
	Messages    []aiChatMessage `json:"messages"`
	Temperature float64         `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

type aiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type aiChatResponse struct {
	Choices []struct {
		Message aiChatMessage `json:"message"`
	} `json:"choices"`
	Usage *aiUsage `json:"usage,omitempty"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type aiChatStreamResponse struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *aiUsage `json:"usage,omitempty"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type AIStreamMeta struct {
	UsedStream   bool
	ChunkCount   int
	ContentBytes int
	TokenUsage   int
}

func NewAIClient(cfg *config.AIConfig) *AIClient {
	return &AIClient{
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		apiKey:    cfg.APIKey,
		model:     cfg.Model,
		sessionID: newSessionID(),
		client: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

func getAITimeout() time.Duration {
	if v := os.Getenv("AI_TIMEOUT_SECONDS"); v != "" {
		if sec, err := strconv.Atoi(v); err == nil && sec > 0 {
			return time.Duration(sec) * time.Second
		}
	}
	return 300 * time.Second
}

func NewAIClientWithConfig(baseURL, apiKey, model string) *AIClient {
	return &AIClient{
		baseURL:   strings.TrimRight(baseURL, "/"),
		apiKey:    apiKey,
		model:     model,
		sessionID: newSessionID(),
		client:    &http.Client{Timeout: getAITimeout()},
	}
}

func (c *AIClient) chatCompletionsURL() string {
	if strings.HasSuffix(c.baseURL, "/chat/completions") {
		return c.baseURL
	}
	if strings.HasSuffix(c.baseURL, "/v1") {
		return c.baseURL + "/chat/completions"
	}
	return c.baseURL + "/v1/chat/completions"
}

func (c *AIClient) GenerateExerciseJSON(prompt string) (string, string, error) {
	content, raw, _, err := c.GenerateExerciseJSONStream(prompt, nil)
	return content, raw, err
}

// GenerateText is a generic chat-completion method for plain text output.
func (c *AIClient) GenerateText(systemPrompt, userPrompt string) (string, error) {
	return c.Chat([]aiChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	})
}

// Chat sends a multi-turn conversation to the AI and returns the assistant reply.
func (c *AIClient) Chat(messages []aiChatMessage) (string, error) {
	reqBody := aiChatRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: 0.7,
		Stream:      false,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", errors.NewInternalError("AI 请求编码失败", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.chatCompletionsURL(), bytes.NewReader(payload))
	if err != nil {
		return "", errors.NewInternalError("AI 请求创建失败", err)
	}
	c.applyHeaders(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", errors.NewInternalError("AI 请求失败", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		return "", errors.NewInternalError("AI 服务返回错误", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body)))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errors.NewInternalError("AI 响应读取失败", err)
	}

	var parsed aiChatResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", errors.NewInternalError("AI 响应解析失败", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", errors.NewInternalError("AI 服务返回错误", fmt.Errorf(parsed.Error.Message))
	}
	if len(parsed.Choices) == 0 {
		return "", errors.NewValidationError("AI 未返回可用内容")
	}

	if parsed.Usage != nil && parsed.Usage.TotalTokens > 0 {
		c.reportTokens(parsed.Usage.TotalTokens)
	}

	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func (c *AIClient) GenerateExerciseJSONStream(prompt string, onChunk func(string)) (string, string, AIStreamMeta, error) {
	reqBody := aiChatRequest{
		Model: c.model,
		Messages: []aiChatMessage{
			{
				Role:    "system",
				Content: "You are a quiz generator. Return JSON only.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Temperature: 0.3,
		Stream:      true,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", AIStreamMeta{}, errors.NewInternalError("AI 请求编码失败", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.chatCompletionsURL(), bytes.NewReader(payload))
	if err != nil {
		return "", "", AIStreamMeta{}, errors.NewInternalError("AI 请求创建失败", err)
	}
	c.applyHeaders(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", AIStreamMeta{}, errors.NewInternalError("AI 请求失败", err)
	}
	defer resp.Body.Close()

	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	if resp.StatusCode >= http.StatusBadRequest {
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return "", "", AIStreamMeta{}, errors.NewInternalError("AI 响应读取失败", readErr)
		}
		return "", string(body), AIStreamMeta{}, errors.NewInternalError("AI 服务返回错误", fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body)))
	}

	if strings.Contains(contentType, "text/event-stream") {
		content, rawResp, meta, err := parseStreamingChatCompletionReader(resp.Body, onChunk)
		if err != nil {
			return "", rawResp, AIStreamMeta{}, errors.NewInternalError("AI 流式响应解析失败", err)
		}
		c.reportTokens(meta.TokenUsage)
		return content, rawResp, meta, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", AIStreamMeta{}, errors.NewInternalError("AI 响应读取失败", err)
	}

	content, rawResp, meta, err := parseStreamingChatCompletion(body, onChunk)
	if err == nil {
		c.reportTokens(meta.TokenUsage)
		return content, rawResp, meta, nil
	}

	var parsed aiChatResponse
	if unmarshalErr := json.Unmarshal(body, &parsed); unmarshalErr != nil {
		return "", string(body), AIStreamMeta{}, errors.NewInternalError("AI 响应解析失败", err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", string(body), AIStreamMeta{}, errors.NewInternalError("AI 服务返回错误", fmt.Errorf(parsed.Error.Message))
	}
	if len(parsed.Choices) == 0 {
		return "", string(body), AIStreamMeta{}, errors.NewValidationError("AI 未返回可用内容")
	}

	content = strings.TrimSpace(parsed.Choices[0].Message.Content)
	if content == "" {
		return "", string(body), AIStreamMeta{}, errors.NewValidationError("AI 返回内容为空")
	}

	tokenUsage := 0
	if parsed.Usage != nil && parsed.Usage.TotalTokens > 0 {
		tokenUsage = parsed.Usage.TotalTokens
	}
	c.reportTokens(tokenUsage)

	if onChunk != nil {
		onChunk(content)
	}
	return content, string(body), AIStreamMeta{
		UsedStream:   false,
		ChunkCount:   1,
		ContentBytes: len(content),
		TokenUsage:   tokenUsage,
	}, nil
}

func parseStreamingChatCompletion(body []byte, onChunk func(string)) (string, string, AIStreamMeta, error) {
	return parseStreamingChatCompletionReader(bytes.NewReader(body), onChunk)
}

func parseStreamingChatCompletionReader(reader io.Reader, onChunk func(string)) (string, string, AIStreamMeta, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)

	var rawLines []string
	var contentBuilder strings.Builder
	sawStreamEvent := false
	chunkCount := 0
	contentBytes := 0
	tokenUsage := 0
	lastPayload := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		rawLines = append(rawLines, line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		sawStreamEvent = true
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		lastPayload = payload

		var parsed aiChatStreamResponse
		if err := json.Unmarshal([]byte(payload), &parsed); err != nil {
			return "", strings.Join(rawLines, "\n"), AIStreamMeta{}, err
		}
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", strings.Join(rawLines, "\n"), AIStreamMeta{}, fmt.Errorf(parsed.Error.Message)
		}
		if parsed.Usage != nil && parsed.Usage.TotalTokens > 0 {
			tokenUsage = parsed.Usage.TotalTokens
		}
		for _, choice := range parsed.Choices {
			delta := choice.Delta.Content
			if delta == "" {
				continue
			}
			chunkCount++
			contentBytes += len(delta)
			contentBuilder.WriteString(delta)
			if onChunk != nil {
				onChunk(delta)
			}
		}
	}
	if lastPayload != "" && tokenUsage == 0 {
		var lastResp aiChatStreamResponse
		if err := json.Unmarshal([]byte(lastPayload), &lastResp); err == nil && lastResp.Usage != nil {
			tokenUsage = lastResp.Usage.TotalTokens
		}
	}
	if err := scanner.Err(); err != nil {
		return "", strings.Join(rawLines, "\n"), AIStreamMeta{}, err
	}
	if !sawStreamEvent {
		return "", strings.Join(rawLines, "\n"), AIStreamMeta{}, fmt.Errorf("non-stream response")
	}

	content := strings.TrimSpace(contentBuilder.String())
	if content == "" {
		return "", strings.Join(rawLines, "\n"), AIStreamMeta{}, errors.NewValidationError("AI 返回内容为空")
	}
	return content, strings.Join(rawLines, "\n"), AIStreamMeta{
		UsedStream:   true,
		ChunkCount:   chunkCount,
		ContentBytes: contentBytes,
		TokenUsage:   tokenUsage,
	}, nil
}
