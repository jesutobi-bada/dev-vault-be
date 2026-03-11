package auth

import (
	"dev-vault-be/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates a gin middleware for authentication
func AuthMiddleware(authService *AuthService) gin.HandlerFunc {
	return func(context *gin.Context) {
		authHeader := context.GetHeader("Authorization")
		if authHeader == "" {
			response.JSONError(context, http.StatusUnauthorized, "Missing Authorization header", "No API key provided")
			context.Abort()
			return
		}

		// Header is usually "ApiKey <apiKey>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "ApiKey" {
			response.JSONError(context, http.StatusUnauthorized, "Invalid Authorization format", "Format must be ApiKey <apiKey>")
			context.Abort()
			return
		}

		apiKey := parts[1]
		userID, err := authService.VerifyAPIKey(context.Request.Context(), apiKey)
		if err != nil || userID == "" {
			response.JSONError(context, http.StatusUnauthorized, "Invalid API key", "Key is invalid or unauthorized")
			context.Abort()
			return
		}

		// Store userID in context for subsequent handlers
		context.Set("userID", userID)
		context.Next()
	}
}
