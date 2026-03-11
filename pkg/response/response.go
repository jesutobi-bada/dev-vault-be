package response

import "github.com/gin-gonic/gin"

// Response is the standard JSON response structure for the API
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// JSONSuccess sends a formatted success response
func JSONSuccess(context *gin.Context, statusCode int, message string, data interface{}) {
	context.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// JSONError sends a formatted error response
func JSONError(context *gin.Context, statusCode int, message string, errorMessage string) {
	context.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   errorMessage,
	})
}
