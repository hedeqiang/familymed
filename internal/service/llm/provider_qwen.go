package service

import (
	"encoding/json"
	"errors"
	"fmt"
)

// QwenProvider 通义千问提供商
type QwenProvider struct {
	client *HTTPClient
}

// NewQwenProvider 创建通义千问 Provider
func NewQwenProvider() *QwenProvider {
	return &QwenProvider{
		client: DefaultHTTPClient,
	}
}

// 通义千问请求结构
type qwenChatRequest struct {
	Model string `json:"model"`
	Input struct {
		Messages []ChatMessage `json:"messages"`
	} `json:"input"`
	Parameters struct {
		ResultFormat string `json:"result_format"`
	} `json:"parameters"`
}

type qwenVisionRequest struct {
	Model string `json:"model"`
	Input struct {
		Messages []VisionMessage `json:"messages"`
	} `json:"input"`
	Parameters struct {
		ResultFormat string `json:"result_format"`
	} `json:"parameters"`
}

// 通义千问响应结构
type qwenResponse struct {
	Output struct {
		Text    string `json:"text"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	} `json:"output"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// ChatCompletion 通义千问文本对话
func (p *QwenProvider) ChatCompletion(messages []ChatMessage, model string, apiKey string, baseURL string) (string, error) {
	var reqBody qwenChatRequest
	reqBody.Model = model
	reqBody.Input.Messages = messages
	reqBody.Parameters.ResultFormat = "message"

	return p.doRequest(reqBody, apiKey, baseURL)
}

// VisionCompletion 通义千问视觉理解
func (p *QwenProvider) VisionCompletion(messages []VisionMessage, model string, apiKey string, baseURL string, maxTokens int) (string, error) {
	var reqBody qwenVisionRequest
	reqBody.Model = model
	reqBody.Input.Messages = messages
	reqBody.Parameters.ResultFormat = "message"

	return p.doRequest(reqBody, apiKey, baseURL)
}

// doRequest 执行通义千问API请求
func (p *QwenProvider) doRequest(reqBody interface{}, apiKey string, baseURL string) (string, error) {
	apiURL := baseURL + "/services/aigc/text-generation/generation"

	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
	}

	respBody, err := p.client.Post(apiURL, headers, reqBody)
	if err != nil {
		return "", err
	}

	var response qwenResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if response.Code != "" && response.Code != "Success" {
		return "", fmt.Errorf("Qwen API error: %s", response.Message)
	}

	// 优先使用choices中的内容
	if len(response.Output.Choices) > 0 {
		return response.Output.Choices[0].Message.Content, nil
	}

	// 否则使用text字段
	if response.Output.Text != "" {
		return response.Output.Text, nil
	}

	return "", errors.New("no response from Qwen")
}
