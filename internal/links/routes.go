package links

import "github.com/gin-gonic/gin"

func RegisterRoutes(routerGroup *gin.RouterGroup, linksHandler *LinksHandler) {
	links := routerGroup.Group("/links")
	{
		links.GET("/", linksHandler.GetLinks)
		links.POST("/", linksHandler.CreateLink)
	}
}
