package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hedeqiang/familymed/internal/dto/response"
	llm "github.com/hedeqiang/familymed/internal/service/llm"
)

// OCRService OCR识别服务接口
type OCRService interface {
	RecognizeMedicine(imageURL string) (*response.MedicineRecognizeResponse, error)
}

// ocrService OCR识别服务实现
type ocrService struct {
	llmService llm.LLMService
}

// NewOCRService 创建OCR服务
func NewOCRService() OCRService {
	return &ocrService{
		llmService: llm.NewLLMService(),
	}
}

// RecognizeMedicine 识别药品信息
func (s *ocrService) RecognizeMedicine(imageURL string) (*response.MedicineRecognizeResponse, error) {
	if imageURL == "" {
		return nil, errors.New("image URL is required")
	}

	// 构建识别prompt
	prompt := `请识别图片中的药品信息,并以JSON格式返回以下字段:
{
  "name": "药品名称",
  "manufacturer": "生产厂家",
  "spec": "规格(如0.3g×24粒)",
  "approval_number": "批准文号(国药准字...)",
  "expire_date": "有效期(YYYY-MM-DD格式,如果只有年月则填当月最后一天)",
  "barcode": "条形码",
  "confidence": 0.95
}

注意:
1. 只返回JSON,不要其他说明
2. 如果某个字段无法识别,该字段值设为空字符串""
3. confidence为识别置信度,范围0-1
4. 有效期格式必须是YYYY-MM-DD`

	// 构建视觉消息
	messages := []llm.VisionMessage{
		{
			Role: "user",
			Content: []llm.VisionContent{
				{
					Type: "text",
					Text: prompt,
				},
				{
					Type: "image_url",
					ImageURL: &llm.ImageURL{
						URL: imageURL,
					},
				},
			},
		},
	}

	// 调用LLM视觉理解
	content, err := s.llmService.VisionCompletion(messages)
	if err != nil {
		return nil, fmt.Errorf("vision recognition failed: %w", err)
	}

	// 提取JSON部分
	jsonStr := extractJSON(content)

	// 解析识别结果
	var result response.MedicineRecognizeResponse
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse recognition result: %w, content: %s", err, content)
	}

	return &result, nil
}

// extractJSON 从文本中提取JSON
func extractJSON(text string) string {
	// 移除markdown代码块标记
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	// 查找JSON对象的开始和结束
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")

	if start >= 0 && end > start {
		return text[start : end+1]
	}

	return text
}
