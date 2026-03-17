package main

import (
	"order-service/config"
	"order-service/handlers"
	"order-service/middleware"
	"order-service/models"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(&models.Product{}, &models.Order{})

	// Seed products
	config.DB.Create(&models.Product{Name: "Laptop", Price: 50000})
	config.DB.Create(&models.Product{Name: "Phone", Price: 20000})

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/products", handlers.GetProducts)
	protected.POST("/order", handlers.PlaceOrder)
	protected.POST("/cart/add", handlers.AddToCart)
	protected.GET("/cart", handlers.GetCart)
	r.Run(":8082")
}
