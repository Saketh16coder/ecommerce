package main

import (
	"warehouse-service/config"
	"warehouse-service/kafka"
)

func main() {

	config.ConnectDB()

	kafka.StartConsumer()
}
