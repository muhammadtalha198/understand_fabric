package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/muhammadtalha198/did-sdk-apis/apperrors"
	"github.com/muhammadtalha198/did-sdk-apis/config"
	"github.com/muhammadtalha198/did-sdk-apis/utils"
)

// RequireAPIKey allows only callers that send the expected API key header.
// Uses SendAppError so 401 responses share the same envelope as domain errors.
func RequireAPIKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Fail closed: if key is missing in env, block all requests.
		if config.APIKey == "" {
			utils.SendAppError(c, apperrors.NewFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromEndpoint, http.StatusUnauthorized, "API authentication is not configured"))
			c.Abort()
			return
		}

		provided := c.GetHeader(config.APIKeyHeader)
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(config.APIKey)) != 1 {
			utils.SendAppError(c, apperrors.NewFrom(apperrors.ErrorTypeEndpoint, apperrors.ErrorFromEndpoint, http.StatusUnauthorized, "Unauthorized"))
			c.Abort()
			return
		}

		c.Next()
	}
}
