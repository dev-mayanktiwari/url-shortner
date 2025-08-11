package main

import (
	"log"

	"github.com/dev-mayanktiwari/url-shortner/internal/api-gateway/handler"
	"github.com/dev-mayanktiwari/url-shortner/internal/api-gateway/middleware"
	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	router := gin.New()

	router.GET("/health", handler.HealthCheck())
	router.POST("/auth/register", handler.ProxyToAuth(cfg))
	router.POST("/auth/login", handler.ProxyToAuth(cfg))
	
	protected := router.Group("/api")
	protected.Use(middleware.AuthRequired())
	protected.POST("/shorten", handler.ProxyToShortner(cfg))
	
	router.GET("/:code", handler.ProxyToRedirector(cfg))

	log.Printf("Starting API Gateway on port %s", cfg.Port)

	router.Run(":" + cfg.Port)
}
