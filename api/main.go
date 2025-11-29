package main

import (
	"github.com/ThyagoFontenele/Nutritiouz/config"
	"github.com/ThyagoFontenele/Nutritiouz/router"
)

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")

	err := config.Init()
	if err != nil {
		logger.Errorf("config initialization err: %v", err)
		return
	}

	// err = queue.InitializeRabbitMQ()
	// if err != nil {
	// 	logger.Errorf("rabbitmq initialization err: %v", err)
	// 	return
	// }
	// defer queue.Close()

	// queue.StartEmailConsumer()

	router.Initialize()
}
