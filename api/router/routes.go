package router

import (
	"github.com/ThyagoFontenele/Healthy/handler"
	"github.com/ThyagoFontenele/Healthy/middleware"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	handler.InitializeHandler()
	basePath := "/api"
	r := router.Group(basePath)
	{
		//USER
		r.GET("/user", middleware.RequireAuth, handler.ShowUserHandler)
		r.POST("/user", handler.CreateUserHandler)
		r.DELETE("/user", middleware.RequireAuth, handler.DeleteUserHandler)
		r.PUT("/user", middleware.RequireAuth, handler.UpdateUserHandler)
		//Auth
		r.GET("/login", handler.LoginHandler)
	}
}
