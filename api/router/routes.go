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
		//Session
		r.GET("/sessionInfo", middleware.Auth, handler.ShowSessionInfoHandler)
		//USER
		r.GET("/user", middleware.RequireAuth, handler.ShowUserHandler)
		r.DELETE("/user", middleware.RequireAuth, handler.DeleteUserHandler)
		r.PUT("/user", middleware.RequireAuth, handler.UpdateUserHandler)
		r.POST("/user", handler.CreateUserHandler)
		//Workout
		r.POST("/workout", middleware.RequireAuth, handler.CreateWorkoutHandler)
		//Auth
		r.POST("/auth/signIn", handler.LoginHandler)
	}
}
