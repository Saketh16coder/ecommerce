package kafka

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
)

func PublishOrder(orderID uint) {

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "orders",
	})

	msg := kafka.Message{
		Value: []byte(fmt.Sprintf("OrderID:%d", orderID)),
	}

	writer.WriteMessages(context.Background(), msg)
}
