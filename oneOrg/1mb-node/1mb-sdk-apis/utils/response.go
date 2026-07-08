package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
)

// SendSuccess sends a standard success JSON response
func SendSuccess(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

// SendError sends a standard error JSON response
func SendError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{
		"success": false,
		"message": message,
	})
}

// SendErrorWithType sends a standard error response with typed metadata.
func SendErrorWithType(c *gin.Context, statusCode int, message string, errorType string) {
	c.JSON(statusCode, gin.H{
		"success":   false,
		"message":   message,
		"errorType": errorType,
		"errorFrom": string(apperrors.ErrorFromUnknown),
	})
}

// SendAppError writes a JSON error body aligned with apperrors.AppError (type, status, message).
func SendAppError(c *gin.Context, e *apperrors.AppError) {
	if e == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success":   false,
			"message":   "Internal server error",
			"errorType": string(apperrors.ErrorTypeSDK),
			"errorFrom": string(apperrors.ErrorFromUnknown),
		})
		return
	}
	c.JSON(e.Status, gin.H{
		"success":   false,
		"message":   e.Error(),
		"errorType": string(e.Type),
		"errorFrom": string(e.From),
	})
}
