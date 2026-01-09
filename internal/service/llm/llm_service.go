package service

import (
	"fmt"

	"github.com/hedeqiang/familymed/internal/config"
)

// LLMService 大语言模型服务接口
type LLMService interface {
	// ChatCompletion 文本对话
	ChatCompletion(messages []ChatMessage) (string, error)
	// VisionCompletion 视觉理解(图文混合)
	VisionCompletion(messages []VisionMessage) (string, error)
}

// ChatMessage 文本消息
type ChatMessage struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"` // 消息内容
}

// VisionMessage 视觉消息
type VisionMessage struct {
	Role    string          `json:"role"`
	Content []VisionContent `json:"content"`
}

// VisionContent 视觉内容(文本或图片)
type VisionContent struct {
	Type     string    `json:"type"`                // text 或 image_url
	Text     string    `json:"text,omitempty"`      // 文本内容
	ImageURL *ImageURL `json:"image_url,omitempty"` // 图片URL
}

// ImageURL 图片URL
type ImageURL struct {
	URL string `json:"url"`
}

// LLMProvider LLM提供商接口(策略模式)
type LLMProvider interface {
	ChatCompletion(messages []ChatMessage, model string, apiKey string, baseURL string) (string, error)
	VisionCompletion(messages []VisionMessage, model string, apiKey string, baseURL string, maxTokens int) (string, error)
}

// llmService LLM服务实现
type llmService struct {
	config   *config.AIConfig
	provider LLMProvider
}

// NewLLMService 创建LLM服务(工厂模式)
func NewLLMService() LLMService {
	cfg := &config.AppConfig.AI
	provider := createProvider(cfg.LLM.Provider)

	return &llmService{
		config:   cfg,
		provider: provider,
	}
}

// createProvider 创建Provider(工厂方法)
func createProvider(providerName string) LLMProvider {
	switch providerName {
	case "openai":
		return NewOpenAIProvider()
	case "zhipu":
		return NewZhipuProvider()
	case "qwen":
		return NewQwenProvider()
	default:
		// 默认使用OpenAI,并记录警告
		fmt.Printf("Warning: unknown provider '%s', falling back to OpenAI\n", providerName)
		return NewOpenAIProvider()
	}
}

// ChatCompletion 文本对话
func (s *llmService) ChatCompletion(messages []ChatMessage) (string, error) {
	return s.provider.ChatCompletion(
		messages,
		s.config.LLM.Model,
		s.config.LLM.APIKey,
		s.config.LLM.BaseURL,
	)
}

// VisionCompletion 视觉理解
func (s *llmService) VisionCompletion(messages []VisionMessage) (string, error) {
	maxTokens := 500
	if s.config.LLM.MaxTokens > 0 {
		maxTokens = s.config.LLM.MaxTokens
	}

	return s.provider.VisionCompletion(
		messages,
		s.config.LLM.Model,
		s.config.LLM.APIKey,
		s.config.LLM.BaseURL,
		maxTokens,
	)
}
