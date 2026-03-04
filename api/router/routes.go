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
		r.POST("/auth/logout", handler.LogoutHandler)
		//Session
		r.GET("/sessionInfo", middleware.Auth, handler.ShowSessionInfoHandler)
		//User
		r.DELETE("/user", middleware.RequireAuth, handler.DeleteUserHandler)
		r.PUT("/user", middleware.RequireAuth, handler.UpdateUserHandler)
		r.POST("/user", handler.CreateUserHandler)
		//UserFood
		r.GET("/food/search", middleware.RequireAuth, handler.SearchUserFoodHandler)
		r.POST("/meal/food", middleware.RequireAuth, handler.SaveMealFoodHandler)
		r.GET("/meal", middleware.RequireAuth, handler.ListMealsHandler)
		r.DELETE("/meal/food", middleware.RequireAuth, handler.RemoveFoodFromMealHandler)
		//r.DELETE("/meal/food", middleware.RequireAuth, handler.DeleteMealHandler)
		//Nutri-Chat
		r.POST("/ai/food/macro", middleware.RequireAuth, handler.GetFoodMacroHandler)
		r.POST("/ai/food/replace", middleware.RequireAuth, handler.ReplaceFoodHandler)
	}
}
