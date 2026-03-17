package handlers

import (
	"net/http"
	"order-service/models"
	"sync"

	"github.com/gin-gonic/gin"
)

// In-memory cart storage
var cartStore = make(map[uint][]models.CartItem)
var mutex = &sync.Mutex{}

type AddToCartRequest struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

// Add item to cart
func AddToCart(c *gin.Context) {

	var req AddToCartRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := uint(1) // will improve later using JWT

	mutex.Lock()
	defer mutex.Unlock()

	cartStore[userID] = append(cartStore[userID], models.CartItem{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Item added to cart",
		"cart":    cartStore[userID],
	})
}

// Get cart items
func GetCart(c *gin.Context) {

	userID := uint(1)

	mutex.Lock()
	defer mutex.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"cart": cartStore[userID],
	})
}

// Clear cart after order
func ClearCart(userID uint) {
	mutex.Lock()
	defer mutex.Unlock()

	delete(cartStore, userID)
}
