package router

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Initialize() {
	router := gin.Default()

	frontendOrigin := os.Getenv("FRONTEND_ORIGIN") // ex: https://app.seudominio.com
	allowOrigins := []string{frontendOrigin}
	allowCredentials := true
	if frontendOrigin == "" {
		// If no origin is configured, fall back to allowing all origins
		// and disable credentials to avoid CORS validation errors.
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
