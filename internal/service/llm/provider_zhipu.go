package service

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ZhipuProvider 智谱AI提供商
type ZhipuProvider struct {
	client *HTTPClient
}

// NewZhipuProvider 创建智谱AI Provider
func NewZhipuProvider() *ZhipuProvider {
	return &ZhipuProvider{
		client: DefaultHTTPClient,
	}
}

// 智谱请求结构
type zhipuChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type zhipuVisionRequest struct {
	Model    string          `json:"model"`
	Messages []VisionMessage `json:"messages"`
}

// 智谱响应结构
type zhipuResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

// ChatCompletion 智谱文本对话
func (p *ZhipuProvider) ChatCompletion(messages []ChatMessage, model string, apiKey string, baseURL string) (string, error) {
	reqBody := zhipuChatRequest{
		Model:    model,
		Messages: messages,
	}

	return p.doRequest(reqBody, apiKey, baseURL)
}

// VisionCompletion 智谱视觉理解
func (p *ZhipuProvider) VisionCompletion(messages []VisionMessage, model string, apiKey string, baseURL string, maxTokens int) (string, error) {
	// 智谱GLM-4V支持视觉理解
	reqBody := zhipuVisionRequest{
		Model:    model,
		Messages: messages,
	}

	return p.doRequest(reqBody, apiKey, baseURL)
}

// doRequest 执行智谱API请求
func (p *ZhipuProvider) doRequest(reqBody interface{}, apiKey string, baseURL string) (string, error) {
	apiURL := baseURL + "/api/paas/v4/chat/completions"

	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
	}

	respBody, err := p.client.Post(apiURL, headers, reqBody)
	if err != nil {
		return "", err
	}

	var response zhipuResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Error != nil {
		return "", fmt.Errorf("Zhipu API error: %s", response.Error.Message)
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no response from Zhipu")
	}

	return response.Choices[0].Message.Content, nil
}
