package main

import (
	"github.com/ThyagoFontenele/Healthy/config"
	"github.com/ThyagoFontenele/Healthy/router"
)

var (
	logger *config.Logger
)

func main() {
	logger = config.GetLogger("main")
	// Initialize Configs
	err := config.Init()
	if err != nil {
		logger.Errorf("config initialization err: %v", err)
		return
	}

	// Initialize Router
	router.Initialize()
}
