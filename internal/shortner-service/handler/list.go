package handler

import (
	"net/http"
	"strconv"

	"github.com/dev-mayanktiwari/url-shortner/internal/shortner-service/service"
	"github.com/gin-gonic/gin"
)

func ListHandler(svc *service.ShortnerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ownerIDStr := c.GetHeader("X-User-ID")
		ownerID, err := strconv.ParseInt(ownerIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user"})
			return
		}
		links, err := svc.ListUserLinks(ownerID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch links"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"links": links})
	}
}

