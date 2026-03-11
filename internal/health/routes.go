package health

import "github.com/gin-gonic/gin"

func RegisterRoutes(routerGroup *gin.RouterGroup, healthHandler *HealthHandler) {
	routerGroup.GET("/healthz", healthHandler.Check)
}
