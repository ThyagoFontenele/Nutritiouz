package router

import (
	"github.com/ThyagoFontenele/Nutritiouz/handler"
	"github.com/ThyagoFontenele/Nutritiouz/middleware"
	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	handler.InitializeHandler()
	basePath := "/api"
	r := router.Group(basePath)
	{
		//Auth
		r.POST("/auth/signIn", handler.LoginHandler)
		//Session
		r.GET("/sessionInfo", middleware.Auth, handler.ShowSessionInfoHandler)
		//User
		r.GET("/user", middleware.RequireAuth, handler.ShowUserHandler)
		r.DELETE("/user", middleware.RequireAuth, handler.DeleteUserHandler)
		r.PUT("/user", middleware.RequireAuth, handler.UpdateUserHandler)
		r.POST("/user", handler.CreateUserHandler)
		//UserFood
		r.POST("/food", middleware.RequireAuth, handler.CreateUserFoodHandler)
		r.GET("/food", middleware.RequireAuth, handler.ShowUserFoodHandler)
		r.GET("/foods", middleware.RequireAuth, handler.ListUserFoodHandler)
		r.PUT("/food", middleware.RequireAuth, handler.UpdateUserFoodHandler)
		r.DELETE("/food", middleware.RequireAuth, handler.DeleteUserFoodHandler)
		//Nutri-Chat
		r.POST("/ai/food/substitution", middleware.RequireAuth, handler.SubstitutionHandler)
	}
}
