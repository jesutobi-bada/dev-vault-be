package tags

import (
	"net/http"

	"dev-vault-be/pkg/response"

	"github.com/gin-gonic/gin"
)

type TagsHandler struct {
	service *TagsService
}

func NewTagsHandler(tagsService *TagsService) *TagsHandler {
	return &TagsHandler{service: tagsService}
}

func (tagsHandler *TagsHandler) GetTags(context *gin.Context) {
	response.JSONSuccess(context, http.StatusOK, "Tags retrieved successfully", nil)
}
