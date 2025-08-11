package main

import (
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/handler"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/repository"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/service"
	"github.com/dev-mayanktiwari/url-shortner/pkg/config"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()
	db, _ := gorm.Open(postgres.Open(cfg.DBURL), &gorm.Config{})

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo)

	r := gin.Default()
	r.POST("/register", handler.RegisterHandle(authSvc))
	r.POST("/login", handler.LoginHandler(authSvc))

	r.Run(":" + cfg.AuthServicePort)
}
