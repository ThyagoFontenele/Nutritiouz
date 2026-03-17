package router

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Initialize() {
	router := gin.Default()

	frontendOrigin := strings.TrimSpace(os.Getenv("FRONTEND_ORIGIN")) // ex: https://app.seudominio.com
	var allowOrigins []string
	allowCredentials := true

	// Handle empty or explicit wildcard origin: allow all origins but disable credentials
	if frontendOrigin == "" || frontendOrigin == "*" {
		allowOrigins = []string{"*"}
		allowCredentials = false
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: allowCredentials,
	}))

	initializeRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	router.Run("0.0.0.0:" + port)
}
