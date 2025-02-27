package router

import (
	"github.com/ThyagoFontenele/Healthy/handler"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	handler.InitializeHandler()
	basePath := "/api"
	r := router.Group(basePath)
	{
		//USER
		r.GET("/user", handler.ShowUserHandler)
		r.POST("/user", handler.CreateUserHandler)
		r.DELETE("/user", handler.DeleteUserHandler)
		r.PUT("/user", handler.UpdateUserHandler)
		r.GET("/users", handler.ListUsersHandler)
	}
}
