package scrapbook

import (
	"net/http"

	"dev-vault-be/pkg/response"

	"github.com/gin-gonic/gin"
)

type ScrapbookHandler struct {
	service *ScrapbookService
}

func NewScrapbookHandler(scrapbookService *ScrapbookService) *ScrapbookHandler {
	return &ScrapbookHandler{service: scrapbookService}
}

func (scrapbookHandler *ScrapbookHandler) Scrape(context *gin.Context) {
	response.JSONSuccess(context, http.StatusOK, "Scrape successful", nil)
}
