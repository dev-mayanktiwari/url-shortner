package handler

import (
	"net/http"
	"strconv"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/service"
	"github.com/gin-gonic/gin"
)

type ShortenInput struct {
	URL string `json:"url" binding:"required,url"`
}

func ShortenHandler(svc *service.ShortnerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input ShortenInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ownerIdStr := c.GetHeader("X-User-Id")
		ownerID, err := strconv.ParseInt(ownerIdStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})

			return
		}

		shortenURL, err := svc.GenerateShortCode(input.URL, ownerID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"short_code": shortenURL,
			"url":        input.URL,
		})
	}
}
