package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)
type Config struct {
	// Gateway
	Port string
	
	// Service Ports
	AuthServicePort string
	ShortnerServicePort string
	RedirectorServicePort string
	AnalyticsServicePort string
	
	// Database & Cache
	DBURL string
	RedisURL string
	
	// Service URLs (for production or external services)
	AuthServiceURL string
	AnalyticsServiceURL string
	RedirectorServiceURL string
	ShortnerServiceURL string
	
	// Auth
	JWTSecret string
	
	// Environment
	Environment string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))

	// Default ports for each service
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("AUTH_SERVICE_PORT", "8081")
	viper.SetDefault("SHORTNER_SERVICE_PORT", "8082")
	viper.SetDefault("REDIRECTOR_SERVICE_PORT", "8083")
	viper.SetDefault("ANALYTICS_SERVICE_PORT", "8084")
	
	// Default service URLs (localhost for development)
	viper.SetDefault("AUTH_SERVICE_URL", "http://localhost:8081")
	viper.SetDefault("SHORTENER_SERVICE_URL", "http://localhost:8082")
	viper.SetDefault("REDIRECTOR_SERVICE_URL", "http://localhost:8083")
	viper.SetDefault("ANALYTICS_SERVICE_URL", "http://localhost:8084")
	
	// Other defaults
	viper.SetDefault("DB_URL", "postgres://user:pass@localhost:5432/db")
	viper.SetDefault("ENVIRONMENT", "development")
	viper.SetDefault("JWT_SECRET", "jwtsecret")

	// Try to read config file, but don't fail if it doesn't exist
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("No config file found, using environment variables and .env file: %v", err)
	}

	cfg := &Config{
		// Gateway
		Port: viper.GetString("PORT"),
		
		// Service Ports
		AuthServicePort: viper.GetString("AUTH_SERVICE_PORT"),
		ShortnerServicePort: viper.GetString("SHORTNER_SERVICE_PORT"),
		RedirectorServicePort: viper.GetString("REDIRECTOR_SERVICE_PORT"),
		AnalyticsServicePort: viper.GetString("ANALYTICS_SERVICE_PORT"),
		
		// Database & Cache
		DBURL: viper.GetString("DB_URL"),
		RedisURL: viper.GetString("REDIS_URL"),
		
		// Service URLs
		AuthServiceURL: viper.GetString("AUTH_SERVICE_URL"),
		AnalyticsServiceURL: viper.GetString("ANALYTICS_SERVICE_URL"),
		RedirectorServiceURL: viper.GetString("REDIRECTOR_SERVICE_URL"),
		ShortnerServiceURL: viper.GetString("SHORTENER_SERVICE_URL"),
		
		// Auth & Environment
		JWTSecret: viper.GetString("JWT_SECRET"),
		Environment: viper.GetString("ENVIRONMENT"),
	}
	
	// If in production, construct URLs from environment or use provided URLs
	// This allows flexibility for both container orchestration and manual URL setting
	if cfg.Environment == "production" {
		if cfg.AuthServiceURL == "http://localhost:8081" {
			// If URL wasn't overridden, construct from environment
			cfg.AuthServiceURL = constructServiceURL("AUTH_SERVICE", cfg.AuthServicePort)
		}
		if cfg.ShortnerServiceURL == "http://localhost:8082" {
			cfg.ShortnerServiceURL = constructServiceURL("SHORTNER_SERVICE", cfg.ShortnerServicePort)
		}
		if cfg.RedirectorServiceURL == "http://localhost:8083" {
			cfg.RedirectorServiceURL = constructServiceURL("REDIRECTOR_SERVICE", cfg.RedirectorServicePort)
		}
		if cfg.AnalyticsServiceURL == "http://localhost:8084" {
			cfg.AnalyticsServiceURL = constructServiceURL("ANALYTICS_SERVICE", cfg.AnalyticsServicePort)
		}
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is not set")
	}

	// Redis is optional for now
	// if cfg.RedisURL == "" {
	//	log.Fatal("REDIS_URL is not set")
	// }
	
	return cfg
}

// constructServiceURL builds service URL from environment variables or defaults
func constructServiceURL(serviceName, port string) string {
	// Try to get service host from environment (useful for container orchestration)
	hostEnvVar := fmt.Sprintf("%s_HOST", serviceName)
	host := os.Getenv(hostEnvVar)
	
	if host == "" {
		// Default to localhost if no host specified
		host = "localhost"
	}
	
	// Check if we need HTTPS
	protocol := "http"
	if os.Getenv("USE_HTTPS") == "true" {
		protocol = "https"
	}
	
	return fmt.Sprintf("%s://%s:%s", protocol, host, port)
}

// GetServicePort returns the port for a specific service
func (c *Config) GetServicePort(serviceName string) string {
	switch serviceName {
	case "auth":
		return c.AuthServicePort
	case "shortner":
		return c.ShortnerServicePort
	case "redirector":
		return c.RedirectorServicePort
	case "analytics":
		return c.AnalyticsServicePort
	case "gateway":
		return c.Port
	default:
		return ""
	}
}