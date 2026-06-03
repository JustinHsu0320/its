package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// APIResponse is the unified response format for all API endpoints.
//
// 規範對照：AGENT_SKILL_BACKEND.md §8.4 統一回應格式。
// 與 set-usc 後端一字不差，確保前端 lib/api.ts 的解析邏輯可直接共用。
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     *APIError   `json:"error,omitempty"`
	RequestID string      `json:"request_id"`
	Timestamp int64       `json:"timestamp"`
	Meta      *PageMeta   `json:"meta,omitempty"`
}

// APIError represents an error in the API response.
//
// §8.4：禁止把內部錯誤堆疊回傳給 client，只給 code + message。
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// PageMeta contains pagination metadata for list endpoints.
type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

func getRequestID(c *gin.Context) string {
	return c.GetString("request_id")
}

// OK sends a successful response with data.
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Success:   true,
		Data:      data,
		RequestID: getRequestID(c),
		Timestamp: time.Now().Unix(),
	})
}

// OKWithMeta sends a successful response with data and pagination metadata.
func OKWithMeta(c *gin.Context, data interface{}, meta *PageMeta) {
	c.JSON(http.StatusOK, APIResponse{
		Success:   true,
		Data:      data,
		RequestID: getRequestID(c),
		Timestamp: time.Now().Unix(),
		Meta:      meta,
	})
}

// Created sends a 201 response.
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, APIResponse{
		Success:   true,
		Data:      data,
		RequestID: getRequestID(c),
		Timestamp: time.Now().Unix(),
	})
}

// Err sends an error response with the given status code.
func Err(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    statusCode,
			Message: message,
		},
		RequestID: getRequestID(c),
		Timestamp: time.Now().Unix(),
	})
}

// BadRequest sends a 400 response.
func BadRequest(c *gin.Context, message string) { Err(c, http.StatusBadRequest, message) }

// Unauthorized sends a 401 response.
func Unauthorized(c *gin.Context, message string) { Err(c, http.StatusUnauthorized, message) }

// Forbidden sends a 403 response.
func Forbidden(c *gin.Context, message string) { Err(c, http.StatusForbidden, message) }

// NotFound sends a 404 response.
func NotFound(c *gin.Context, message string) { Err(c, http.StatusNotFound, message) }

// TooManyRequests sends a 429 response.
func TooManyRequests(c *gin.Context, message string) { Err(c, http.StatusTooManyRequests, message) }

// InternalError sends a 500 response.
func InternalError(c *gin.Context, message string) { Err(c, http.StatusInternalServerError, message) }
