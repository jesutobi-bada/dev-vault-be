package scrapbook

import "github.com/gin-gonic/gin"

func RegisterRoutes(routerGroup *gin.RouterGroup, scrapbookHandler *ScrapbookHandler) {
	scrapbook := routerGroup.Group("/scrape")
	{
		scrapbook.POST("/", scrapbookHandler.Scrape)
	}
}
