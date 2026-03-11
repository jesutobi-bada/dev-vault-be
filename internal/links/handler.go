package links

import (
	"net/http"

	"dev-vault-be/pkg/response"

	"github.com/gin-gonic/gin"
)

type LinksHandler struct {
	service *LinksService
}

func NewLinksHandler(linksService *LinksService) *LinksHandler {
	return &LinksHandler{service: linksService}
}

func (linksHandler *LinksHandler) GetLinks(context *gin.Context) {
	response.JSONSuccess(context, http.StatusOK, "Links retrieved successfully", nil)
}

func (linksHandler *LinksHandler) CreateLink(context *gin.Context) {
	response.JSONSuccess(context, http.StatusCreated, "Link created successfully", nil)
}
