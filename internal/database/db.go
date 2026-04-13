package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Jeskaai/jupiter-api-gateway/internal/database"
	"github.com/Jeskaai/jupiter-api-gateway/internal/handlers"
	"github.com/Jeskaai/jupiter-api-gateway/internal/middleware"
	"github.com/Jeskaai/jupiter-api-gateway/pkg/models"
)

func main() {
	godotenv.Load()

	r := gin.Default()

	// DB
	if err := database.ConnectDatabase(); err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	database.DB.AutoMigrate(&models.User{})

	// Public routes
	r.POST("/api/v1/auth/register", handlers.Register)
	r.POST("/api/v1/auth/login", handlers.Login)

	// Protected routes
	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuthMiddleware())

	protected.GET("/profile", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Protected route"})
	})

	r.Run(":8080")
}