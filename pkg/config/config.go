package config

import (
	"log"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)
type Config struct {
	Port string
	DBURL string
	RedisURL string
	AuthServiceURL string
	AnalyticsServiceURL string
	RedirectorServiceURL string
	ShortnerServiceURL string
	JWTSecret string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(nil)

	viper.SetDefault("PORT", "8080")
    viper.SetDefault("AUTH_SERVICE_URL", "http://localhost:8081")
    viper.SetDefault("SHORTENER_SERVICE_URL", "http://localhost:8082")
    viper.SetDefault("REDIRECTOR_SERVICE_URL", "http://localhost:8083")
    viper.SetDefault("ANALYTICS_SERVICE_URL", "http://localhost:8084")
    viper.SetDefault("DB_URL", "postgres://user:pass@localhost:5432/db")
    viper.SetDefault("DEBUG_MODE", false)
	viper.SetDefault("JWTSecret", "jwtsecret")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatal("Error reading config file", err)
	}

	cfg := &Config{
		Port: viper.GetString("PORT"),
		DBURL: viper.GetString("DB_URL"),
		RedisURL: viper.GetString("REDIS_URL"),
		AuthServiceURL: viper.GetString("AUTH_SERVICE_URL"),
		AnalyticsServiceURL: viper.GetString("ANALYTICS_SERVICE_URL"),
		RedirectorServiceURL: viper.GetString("REDIRECTOR_SERVICE_URL"),
		ShortnerServiceURL: viper.GetString("SHORTENER_SERVICE_URL"),
		JWTSecret: viper.GetString("JWT_SECRET"),
	}

	if cfg.DBURL == "" {
		log.Fatal("DB_URL is not set")
	}

	if cfg.RedisURL == "" {
		log.Fatal("REDIS_URL is not set")
	}
	
	return cfg
}