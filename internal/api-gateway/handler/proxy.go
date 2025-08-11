package handler

import (
	"io"
	"net/http"

	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/gin-gonic/gin"
)

func ProxyToAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetURL := cfg.AuthServiceURL + c.Request.URL.Path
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
		targetURL := cfg.ShortnerServiceURL + c.Request.URL.Path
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
