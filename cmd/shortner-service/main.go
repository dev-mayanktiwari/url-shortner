package main

import (
	"log"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/handler"
	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/model"
	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/repository"
	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/service"
	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	db, err := gorm.Open(postgres.Open(cfg.DBURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate the schema
	err = db.AutoMigrate(&model.URLMapping{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	urlMappingRepo := repository.NewURLMappingRepository(db)
	shortnerSvc := service.NewShortenerService(urlMappingRepo)

	r := gin.Default()

	r.POST("/shorten", handler.ShortenHandler(shortnerSvc))
	r.GET("/list", handler.ListHandler(shortnerSvc))

	log.Printf("Starting Shortner Service on port %s", cfg.ShortnerServicePort)
	r.Run(":" + cfg.ShortnerServicePort)
}
