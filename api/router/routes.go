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
		r.POST("/meal/food", middleware.RequireAuth, handler.AddFoodToMealHandler)
		r.POST("/meal", middleware.RequireAuth, handler.CreateMealHandler)
		r.GET("/meal", middleware.RequireAuth, handler.ListMealsHandler)
		r.DELETE("/meal", middleware.RequireAuth, handler.DeleteMealHandler)
		//r.DELETE("/meal/food", middleware.RequireAuth, handler.DeleteMealHandler)
		//Nutri-Chat
		r.POST("/ai/food/substitution", middleware.RequireAuth, handler.SubstitutionHandler)
	}
}
