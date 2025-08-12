package main

import (
	"log"
	"net/http"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/model"
	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/repository"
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

	r := gin.Default()

	r.GET("/:code", func(c *gin.Context) {
		code := c.Param("code")
		
		mapping, err := urlMappingRepo.GetByShortCode(code)
		if err != nil || mapping == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
			return
		}

		// Increment click count
		mapping.Clicks++
		urlMappingRepo.Update(mapping)

		// Redirect to original URL
		c.Redirect(http.StatusMovedPermanently, mapping.OriginalURL)
	})

	log.Printf("Starting Redirector Service on port %s", cfg.RedirectorServicePort)
	r.Run(":" + cfg.RedirectorServicePort)
}
