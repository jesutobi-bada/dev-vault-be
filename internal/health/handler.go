package health

import (
	"net/http"

	"dev-vault-be/pkg/response"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (healthHandler *HealthHandler) Check(context *gin.Context) {
	response.JSONSuccess(context, http.StatusOK, "Server is healthy", gin.H{
		"status": "UP",
	})
}
