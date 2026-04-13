package main

import (
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Jeskaai/jupiter-api-gateway/internal/database"
	"github.com/Jeskaai/jupiter-api-gateway/internal/handlers"
	"github.com/Jeskaai/jupiter-api-gateway/internal/middleware"
	"github.com/Jeskaai/jupiter-api-gateway/pkg/models"
)

func main() {
	// Cargar variables de entorno
	godotenv.Load()

	r := gin.Default()

	// Conectar DB
	database.ConnectDatabase()

	// Migrar modelo
	database.DB.AutoMigrate(&models.User{})

	// Rutas públicas
	r.POST("/api/v1/auth/register", handlers.Register)
	r.POST("/api/v1/auth/login", handlers.Login)

	// Rutas protegidas
	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuthMiddleware())

	protected.GET("/profile", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Protected route"})
	})

	r.Run(":8080")
}