package handlers

import (
	"net/http"
	"order-service/config"
	"order-service/kafka"
	"order-service/models"

	"github.com/gin-gonic/gin"
)

func PlaceOrder(c *gin.Context) {

	userID := uint(1) // TODO: replace with JWT extraction later

	// Get cart items
	cartItems, exists := cartStore[userID]

	if !exists || len(cartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cart is empty",
		})
		return
	}

	// Create order
	order := models.Order{
		UserID: userID,
		Status: "CONFIRMED",
	}

	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create order",
		})
		return
	}

	// 🔥 Send event to Kafka
	kafka.PublishOrder(order.ID)

	// 🧹 Clear cart after order placed
	ClearCart(userID)

	c.JSON(http.StatusOK, gin.H{
		"message":  "Order placed successfully",
		"order_id": order.ID,
		"status":   order.Status,
	})
}
