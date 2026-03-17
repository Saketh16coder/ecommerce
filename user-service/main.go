package main

import (
	"user-service/config"
	"user-service/handlers"
	"user-service/middleware"
	"user-service/models"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(&models.User{})

	// Public routes
	r.POST("/signup", handlers.Signup)
	r.POST("/login", handlers.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("/profile", handlers.Profile)

	r.Run(":8081")
}
