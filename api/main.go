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

	router.Initialize()
}
