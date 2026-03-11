package tags

import "github.com/gin-gonic/gin"

func RegisterRoutes(routerGroup *gin.RouterGroup, tagsHandler *TagsHandler) {
	tags := routerGroup.Group("/tags")
	{
		tags.GET("/", tagsHandler.GetTags)
	}
}
