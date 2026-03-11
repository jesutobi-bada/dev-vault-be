package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(routerGroup *gin.RouterGroup, handler *AuthHandler, authService *AuthService) {
	routerGroup.GET("/auth/login/:provider", handler.Login)
	routerGroup.GET("/auth/callback/:provider", handler.OAuthCallback)

	// Protected routes
	auth := routerGroup.Group("/auth")
	auth.Use(AuthMiddleware(authService))
	{
		auth.GET("/profile", handler.Profile)
	}
}
