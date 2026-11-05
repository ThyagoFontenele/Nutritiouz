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
		r.GET("/user/weight-history", middleware.RequireAuth, handler.ListMyWeightHistoryHandler)
		r.PUT("/user/weight", middleware.RequireAuth, handler.UpdateMyWeightHandler)
		r.GET("/user/goals", middleware.RequireAuth, handler.GetMyGoalsHandler)
		r.GET("/user/meal-notes", middleware.RequireAuth, handler.ListMyMealNotesHandler)
		r.GET("/user/food-substitutes", middleware.RequireAuth, handler.ListMyFoodSubstitutesHandler)
		//UserFood
		r.GET("/food", middleware.RequireAuth, handler.ListUserFoodsHandler)
		r.GET("/food/search", middleware.RequireAuth, handler.SearchUserFoodHandler)
		r.POST("/meal/food", middleware.RequireAuth, handler.SaveMealFoodHandler)
		r.POST("/meal/food/batch", middleware.RequireAuth, handler.SaveMealFoodsBatchHandler)
		r.POST("/meal/food/batch/new", middleware.RequireAuth, handler.SaveNewMealFoodsHandler)
		r.POST("/meal/food/substitute", middleware.RequireAuth, handler.SubstituteMealFoodHandler)
		r.GET("/meal", middleware.RequireAuth, handler.ListMealsHandler)
		r.GET("/meal/range", middleware.RequireAuth, handler.ListMealRangeHandler)
		r.DELETE("/meal/food", middleware.RequireAuth, handler.RemoveFoodFromMealHandler)
		//Nutri-Chat
		r.POST("/ai/food/macro", middleware.RequireAuth, handler.GetFoodMacroHandler)
		r.POST("/ai/food/replace", middleware.RequireAuth, handler.ReplaceFoodHandler)
		r.POST("/ai/food/suggestion", middleware.RequireAuth, handler.SuggestFoodHandler)
		r.POST("/ai/food/swap", middleware.RequireAuth, handler.CalorieEquivHandler)
		r.POST("/ai/food/photo", middleware.RequireAuth, handler.FoodPhotoHandler)
		r.POST("/ai/food/text", middleware.RequireAuth, handler.FoodTextHandler)
		r.POST("/ai/food/transcribe", middleware.RequireAuth, handler.FoodTranscribeHandler)
		r.PUT("/ai/history/:id/choice", middleware.RequireAuth, handler.ChooseAiHistoryItemHandler)
		//Nutritionist
		r.POST("/nutritionist", handler.CreateNutritionistHandler)
		r.POST("/auth/nutritionist/signIn", handler.NutritionistLoginHandler)
		r.GET("/nutritionist/patients", middleware.RequireNutritionistAuth, handler.ListPatientsHandler)
		r.POST("/nutritionist/patients", middleware.RequireNutritionistAuth, handler.CreatePatientHandler)
		r.GET("/nutritionist/patients/:id", middleware.RequireNutritionistAuth, handler.GetPatientHandler)
		r.GET("/nutritionist/patients/:id/ai-history", middleware.RequireNutritionistAuth, handler.ListPatientAiHistoryHandler)
		r.DELETE("/nutritionist/patients/:id", middleware.RequireNutritionistAuth, handler.RemovePatientHandler)
		//Nutritionist Notifications (badges; o stream é SSE)
		r.GET("/nutritionist/notifications", middleware.RequireNutritionistAuth, handler.ListNutritionistNotificationsHandler)
		r.GET("/nutritionist/stream", middleware.RequireNutritionistAuth, handler.StreamNutritionistHandler)
		r.GET("/nutritionist/patients/:id/notifications", middleware.RequireNutritionistAuth, handler.GetPatientNotificationsHandler)
		r.POST("/nutritionist/patients/:id/ai-history/seen", middleware.RequireNutritionistAuth, handler.MarkPatientAiHistorySeenHandler)
		r.POST("/nutritionist/invite", middleware.RequireNutritionistAuth, handler.SendInviteHandler)
		//Nutritionist Patient Foods
		r.GET("/nutritionist/patients/:id/foods", middleware.RequireNutritionistAuth, handler.ListPatientFoodsHandler)
		r.POST("/nutritionist/patients/:id/foods", middleware.RequireNutritionistAuth, handler.CreatePatientFoodHandler)
		r.PUT("/nutritionist/patients/:id/foods/:foodId", middleware.RequireNutritionistAuth, handler.UpdatePatientFoodHandler)
		r.DELETE("/nutritionist/patients/:id/foods/:foodId", middleware.RequireNutritionistAuth, handler.DeletePatientFoodHandler)
		r.POST("/nutritionist/patients/:id/foods/:foodId/substitutes", middleware.RequireNutritionistAuth, handler.AddPatientFoodSubstitutesHandler)
		r.DELETE("/nutritionist/patients/:id/foods/:foodId/substitutes/:substituteId", middleware.RequireNutritionistAuth, handler.RemovePatientFoodSubstituteHandler)
		r.GET("/nutritionist/foods/search", middleware.RequireNutritionistAuth, handler.SearchNutritionistFoodsHandler)
		//Nutritionist Patient Goals
		r.GET("/nutritionist/patients/:id/goals", middleware.RequireNutritionistAuth, handler.GetPatientGoalsHandler)
		r.PUT("/nutritionist/patients/:id/goals", middleware.RequireNutritionistAuth, handler.UpdatePatientGoalsHandler)
		//Nutritionist Patient Meal Notes
		r.GET("/nutritionist/patients/:id/meal-notes", middleware.RequireNutritionistAuth, handler.ListPatientMealNotesHandler)
		r.PUT("/nutritionist/patients/:id/meal-notes/:mealType", middleware.RequireNutritionistAuth, handler.UpdatePatientMealNoteHandler)
		//Nutritionist Patient Consultations
		r.GET("/nutritionist/patients/:id/consultations", middleware.RequireNutritionistAuth, handler.ListPatientConsultationsHandler)
		r.POST("/nutritionist/patients/:id/consultations", middleware.RequireNutritionistAuth, handler.CreateConsultationHandler)
		r.GET("/nutritionist/patients/:id/consultations/:consultationId", middleware.RequireNutritionistAuth, handler.GetConsultationHandler)
		r.PUT("/nutritionist/patients/:id/consultations/:consultationId", middleware.RequireNutritionistAuth, handler.UpdateConsultationHandler)
		r.POST("/nutritionist/patients/:id/consultations/:consultationId/finalize", middleware.RequireNutritionistAuth, handler.FinalizeConsultationHandler)
		r.GET("/nutritionist/patients/:id/consultation-summary", middleware.RequireNutritionistAuth, handler.GetLatestConsultationSummaryHandler)
		//Nutritionist Patient Meals
		r.GET("/nutritionist/patients/:id/meals", middleware.RequireNutritionistAuth, handler.ListPatientMealsHandler)
		r.GET("/nutritionist/patients/:id/meals/range", middleware.RequireNutritionistAuth, handler.ListPatientMealRangeHandler)
		r.GET("/nutritionist/patients/:id/weight-history", middleware.RequireNutritionistAuth, handler.ListPatientWeightHistoryHandler)
		//Patient Invites
		r.GET("/user/invites", middleware.RequireAuth, handler.GetPendingInvitesHandler)
		r.PUT("/user/invites/:id", middleware.RequireAuth, handler.RespondInviteHandler)
		//Patient Nutritionist
		r.GET("/user/nutritionist", middleware.RequireAuth, handler.GetMyNutritionistHandler)
		r.DELETE("/user/nutritionist", middleware.RequireAuth, handler.UnlinkNutritionistHandler)
		//Nutritionist AI Feedback
		r.PUT("/nutritionist/patients/:id/ai-history/:historyId/feedback", middleware.RequireNutritionistAuth, handler.UpsertAiHistoryFeedbackHandler)
		r.DELETE("/nutritionist/patients/:id/ai-history/:historyId/feedback", middleware.RequireNutritionistAuth, handler.DeleteAiHistoryFeedbackHandler)
		//Patient Chat (stream é SSE: a conexão fica aberta enquanto a tela estiver)
		r.GET("/user/chat", middleware.RequireAuth, handler.ListMyChatHandler)
		r.GET("/user/chat/unread", middleware.RequireAuth, handler.GetMyChatUnreadHandler)
		r.POST("/user/chat/read", middleware.RequireAuth, handler.MarkMyChatReadHandler)
		r.GET("/user/chat/stream", middleware.RequireAuth, handler.StreamMyChatHandler)
		r.POST("/user/chat/messages", middleware.RequireAuth, handler.SendMyChatMessageHandler)
		r.PUT("/user/chat/messages/:messageId", middleware.RequireAuth, handler.UpdateMyChatMessageHandler)
		r.DELETE("/user/chat/messages/:messageId", middleware.RequireAuth, handler.DeleteMyChatMessageHandler)
		//Nutritionist Patient Chat
		r.GET("/nutritionist/patients/:id/chat", middleware.RequireNutritionistAuth, handler.ListPatientChatHandler)
		r.GET("/nutritionist/patients/:id/chat/unread", middleware.RequireNutritionistAuth, handler.GetPatientChatUnreadHandler)
		r.POST("/nutritionist/patients/:id/chat/read", middleware.RequireNutritionistAuth, handler.MarkPatientChatReadHandler)
		r.GET("/nutritionist/patients/:id/chat/stream", middleware.RequireNutritionistAuth, handler.StreamPatientChatHandler)
		r.POST("/nutritionist/patients/:id/chat/messages", middleware.RequireNutritionistAuth, handler.SendPatientChatMessageHandler)
		r.PUT("/nutritionist/patients/:id/chat/messages/:messageId", middleware.RequireNutritionistAuth, handler.UpdatePatientChatMessageHandler)
		r.DELETE("/nutritionist/patients/:id/chat/messages/:messageId", middleware.RequireNutritionistAuth, handler.DeletePatientChatMessageHandler)
	}
}
