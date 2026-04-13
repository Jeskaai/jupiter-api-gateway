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
	db, err := database.ConnectDatabase()
	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	db.AutoMigrate(&models.User{})

	// Inject dependencies
	authHandler := handlers.NewAuthHandler(db)

	// Public routes
	r.POST("/api/v1/auth/register", authHandler.Register)
	r.POST("/api/v1/auth/login", authHandler.Login)

	// Protected routes
	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuthMiddleware())

	protected.GET("/profile", func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		c.JSON(200, gin.H{
			"message": "Protected route",
			"user_id": userID,
		})
	})

	r.Run(":8080")
}