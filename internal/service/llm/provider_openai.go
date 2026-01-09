package service

import (
	"encoding/json"
	"errors"
	"fmt"
)

// OpenAIProvider OpenAI提供商
type OpenAIProvider struct {
	client *HTTPClient
}

// NewOpenAIProvider 创建OpenAI Provider
func NewOpenAIProvider() *OpenAIProvider {
	return &OpenAIProvider{
		client: DefaultHTTPClient,
	}
}

// OpenAI请求结构
type openAIChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type openAIVisionRequest struct {
	Model     string          `json:"model"`
	Messages  []VisionMessage `json:"messages"`
	MaxTokens int             `json:"max_tokens"`
}

// OpenAI响应结构
type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// ChatCompletion OpenAI文本对话
func (p *OpenAIProvider) ChatCompletion(messages []ChatMessage, model string, apiKey string, baseURL string) (string, error) {
	reqBody := openAIChatRequest{
		Model:    model,
		Messages: messages,
	}

	return p.doRequest(reqBody, apiKey, baseURL)
}

// VisionCompletion OpenAI视觉理解
func (p *OpenAIProvider) VisionCompletion(messages []VisionMessage, model string, apiKey string, baseURL string, maxTokens int) (string, error) {
	reqBody := openAIVisionRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: maxTokens,
	}

	return p.doRequest(reqBody, apiKey, baseURL)
}

// doRequest 执行OpenAI API请求
func (p *OpenAIProvider) doRequest(reqBody interface{}, apiKey string, baseURL string) (string, error) {
	apiURL := baseURL + "/chat/completions"

	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
	}

	respBody, err := p.client.Post(apiURL, headers, reqBody)
	if err != nil {
		return "", err
	}

	var response openAIResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Error != nil {
		return "", fmt.Errorf("OpenAI API error: %s", response.Error.Message)
	}

	if len(response.Choices) == 0 {
		return "", errors.New("no response from OpenAI")
	}

	return response.Choices[0].Message.Content, nil
}
