package kafka

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	"warehouse-service/config"
	"warehouse-service/models"

	"github.com/segmentio/kafka-go"
)

func StartConsumer() {

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "orders",
		GroupID: "warehouse-group",
	})

	fmt.Println("📦 Warehouse consumer started...")

	for {
		msg, err := reader.ReadMessage(context.Background())
		if err != nil {
			log.Println("Error reading message:", err)
			continue
		}

		fmt.Println("Received:", string(msg.Value))

		// Example message: OrderID:1
		parts := strings.Split(string(msg.Value), ":")
		idStr := parts[1]

		orderID, _ := strconv.Atoi(idStr)

		// Update order status
		var order models.Order
		config.DB.First(&order, orderID)

		order.Status = "DISPATCHED"
		config.DB.Save(&order)

		fmt.Println("Order dispatched:", orderID)
	}
}
