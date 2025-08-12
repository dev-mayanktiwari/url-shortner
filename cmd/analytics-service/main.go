package main

import (
	"log"
	"net/http"
	"strconv"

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

	// Get analytics for a specific short code
	r.GET("/analytics/:code", func(c *gin.Context) {
		code := c.Param("code")
		
		mapping, err := urlMappingRepo.GetByShortCode(code)
		if err != nil || mapping == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short_code":   mapping.ShortCode,
			"original_url": mapping.OriginalURL,
			"clicks":       mapping.Clicks,
			"created_at":   mapping.CreatedAt,
			"expires_at":   mapping.ExpiresAt,
		})
	})

	// Get user's analytics summary
	r.GET("/analytics/user/:userId", func(c *gin.Context) {
		userIdStr := c.Param("userId")
		userId, err := strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
			return
		}

		links, err := urlMappingRepo.ListByOwner(userId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch analytics"})
			return
		}

		totalClicks := int64(0)
		for _, link := range links {
			totalClicks += link.Clicks
		}

		c.JSON(http.StatusOK, gin.H{
			"total_links":  len(links),
			"total_clicks": totalClicks,
			"links":        links,
		})
	})

	log.Printf("Starting Analytics Service on port %s", cfg.AnalyticsServicePort)
	r.Run(":" + cfg.AnalyticsServicePort)
}
