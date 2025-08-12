package handler

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/gin-gonic/gin"
)

func ProxyToAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Strip /auth prefix from path
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/auth") {
			path = strings.TrimPrefix(path, "/auth")
		}
		targetURL := cfg.AuthServiceURL + path
		
		req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
			return
		}

		req.Header = c.Request.Header.Clone()
		client := &http.Client{}
		resp, err := client.Do(req)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to proxy request"})
			return
		}

		defer resp.Body.Close()
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)

	}
}

func ProxyToShortner(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Strip /api prefix from path
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") {
			path = strings.TrimPrefix(path, "/api")
		}
		targetURL := cfg.ShortnerServiceURL + path
		
		req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
			return
		}

		req.Header = c.Request.Header.Clone()
		
		// Forward user ID from middleware context to header
		if userID, exists := c.Get("user_id"); exists {
			req.Header.Set("X-User-Id", strings.Trim(strings.Replace(fmt.Sprintf("%v", userID), " ", "", -1), "\""))
		}
		
		client := &http.Client{}
		resp, err := client.Do(req)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to proxy request"})
			return
		}

		defer resp.Body.Close()
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)

	}
}

func ProxyToRedirector(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		shortCode := c.Param("code")
		targetURL := cfg.RedirectorServiceURL + "/" + shortCode
		req, err := http.NewRequest(c.Request.Method, targetURL, c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create request"})
			return
		}

		req.Header = c.Request.Header.Clone()
		client := &http.Client{}
		resp, err := client.Do(req)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to proxy request"})
			return
		}

		defer resp.Body.Close()
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
	}
}
