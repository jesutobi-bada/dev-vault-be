package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"dev-vault-be/internal/auth"
	"dev-vault-be/internal/auth/db"
	"dev-vault-be/internal/database"
	"dev-vault-be/internal/health"
	"dev-vault-be/internal/links"
	"dev-vault-be/internal/scrapbook"
	"dev-vault-be/internal/tags"
	"dev-vault-be/pkg/logger"
)

func main() {
	logger.Init()

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	ctx := context.Background()
	dbConn, err := database.NewDB(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Pool.Close()

	router := gin.Default()

	// CORS Setup
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true // In production, replace with specific origins
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Initialize Services & Handlers (Placeholders)
	healthHandler := health.NewHealthHandler()

	authQueries := db.New(dbConn.Pool)
	authService := auth.NewAuthService(authQueries)
	authHandler := auth.NewAuthHandler(authService)

	linksService := links.NewLinksService()
	linksHandler := links.NewLinksHandler(linksService)

	scrapbookService := scrapbook.NewScrapbookService()
	scrapbookHandler := scrapbook.NewScrapbookHandler(scrapbookService)

	tagsService := tags.NewTagsService()
	tagsHandler := tags.NewTagsHandler(tagsService)

	// Base API Group
	apiV1 := router.Group("/api/v1")

	// Public Routes (within api/v1)
	{
		health.RegisterRoutes(apiV1, healthHandler)
		auth.RegisterRoutes(apiV1, authHandler, authService)
	}

	// Protected Routes (within api/v1)
	protected := apiV1.Group("/")
	protected.Use(auth.AuthMiddleware(authService))
	{
		links.RegisterRoutes(protected, linksHandler)
		scrapbook.RegisterRoutes(protected, scrapbookHandler)
		tags.RegisterRoutes(protected, tagsHandler)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
