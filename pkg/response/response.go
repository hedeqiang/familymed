package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
// @Description API统一响应格式
type Response struct {
	Code      int         `json:"code" example:"0"`                    // 响应码,0表示成功
	Message   string      `json:"message" example:"success"`           // 响应消息
	Data      interface{} `json:"data,omitempty"`                      // 响应数据
	Timestamp int64       `json:"timestamp" example:"1704835200"`      // 时间戳
}

// 错误码定义
const (
	// 成功
	CodeSuccess = 0

	// 通用错误 1000-1999
	CodeError              = 1000
	CodeInvalidParams      = 1001
	CodeUnauthorized       = 1002
	CodeForbidden          = 1003
	CodeNotFound           = 1004
	CodeInternalError      = 1005
	CodeServiceUnavailable = 1006
	CodeServerError        = 1007

	// 用户相关 2000-2999
	CodeUserNotFound  = 2000
	CodeUserExists    = 2001
	CodePasswordWrong = 2002
	CodeTokenInvalid  = 2003
	CodeTokenExpired  = 2004

	// 药品相关 3000-3999
	CodeMedicineNotFound        = 3000
	CodeMedicineExpired         = 3001
	CodeMedicineExists          = 3002
	CodeMedicineCreateFailed    = 3003
	CodeMedicineUpdateFailed    = 3004
	CodeMedicineDeleteFailed    = 3005
	CodeMedicineRecognizeFailed = 3006

	// 提醒相关 4000-4999
	CodeReminderNotFound = 4000
	CodeReminderExists   = 4001

	// AI相关 5000-5999
	CodeAIServiceError = 5000
	CodeOCRFailed      = 5001
	CodeLLMFailed      = 5002
)

// 错误消息映射
var errMsg = map[int]string{
	CodeSuccess:                 "success",
	CodeError:                   "操作失败",
	CodeInvalidParams:           "参数错误",
	CodeUnauthorized:            "未授权",
	CodeForbidden:               "禁止访问",
	CodeNotFound:                "资源不存在",
	CodeInternalError:           "服务器内部错误",
	CodeServiceUnavailable:      "服务不可用",
	CodeServerError:             "服务器错误",
	CodeUserNotFound:            "用户不存在",
	CodeUserExists:              "用户已存在",
	CodePasswordWrong:           "密码错误",
	CodeTokenInvalid:            "Token无效",
	CodeTokenExpired:            "Token已过期",
	CodeMedicineNotFound:        "药品不存在",
	CodeMedicineExpired:         "药品已过期",
	CodeMedicineExists:          "药品已存在",
	CodeMedicineCreateFailed:    "添加药品失败",
	CodeMedicineUpdateFailed:    "更新药品失败",
	CodeMedicineDeleteFailed:    "删除药品失败",
	CodeMedicineRecognizeFailed: "药品识别失败",
	CodeReminderNotFound:        "提醒不存在",
	CodeReminderExists:          "提醒已存在",
	CodeAIServiceError:          "AI服务错误",
	CodeOCRFailed:               "图片识别失败",
	CodeLLMFailed:               "智能问答失败",
}

// GetMsg 获取错误消息
func GetMsg(code int) string {
	msg, ok := errMsg[code]
	if !ok {
		return errMsg[CodeError]
	}
	return msg
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Message:   GetMsg(CodeSuccess),
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// SuccessWithMsg 成功响应(自定义消息)
func SuccessWithMsg(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// Error 错误响应
func Error(c *gin.Context, code int) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		Message:   GetMsg(code),
		Timestamp: time.Now().Unix(),
	})
}

// ErrorWithMsg 错误响应(自定义消息)
func ErrorWithMsg(c *gin.Context, code int, message string) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// ErrorWithData 错误响应(带数据)
func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// Unauthorized 未授权响应
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:      CodeUnauthorized,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
	c.Abort()
}

// Forbidden 禁止访问响应
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Code:      CodeForbidden,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
	c.Abort()
}

// NotFound 资源不存在响应
func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Response{
		Code:      CodeNotFound,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// InternalError 服务器内部错误响应
func InternalError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:      CodeInternalError,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}
