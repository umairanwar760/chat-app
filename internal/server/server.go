package server

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/umairanwar760/chat-app/internal/config"
)

func Start(cfg *config.Config) error {
	// Set Gin mode based on environment
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.Default()

	// Setup routes
	setupRoutes(router)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("Starting server on %s (environment: %s)\n", addr, cfg.Env)

	return router.Run(addr)
}

func setupRoutes(router *gin.Engine) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"message": "Chat App is running",
		})
	})

	// API group for future services
	api := router.Group("/api/v1")
	{
		// Placeholder for chat service routes
		api.GET("/chat", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "Chat service API placeholder",
			})
		})

		// Placeholder for user service routes
		api.GET("/users", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "User service API placeholder",
			})
		})
	}
}
