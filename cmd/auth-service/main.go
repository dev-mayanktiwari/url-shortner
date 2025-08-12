package main

import (
	"log"

	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/handler"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/model"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/repository"
	"github.com/dev-mayanktiwari/url-shortner/internal/auth-service/service"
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
	err = db.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	userRepo := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(userRepo)

	r := gin.Default()
	r.POST("/register", handler.RegisterHandle(authSvc))
	r.POST("/login", handler.LoginHandler(authSvc))

	log.Printf("Starting Auth Service on port %s", cfg.AuthServicePort)
	r.Run(":" + cfg.AuthServicePort)
}
