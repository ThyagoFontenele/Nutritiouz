package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
)

func GetFoodMacroHandler(ctx *gin.Context) {
	var payload map[string]any
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	client := ai.NewClient(ai.ChatModel)

	contextJSON := ai.SerializeContext(payload)
	messages := ai.BuildMessagesFoodMacro(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.Call(ctx, messages)
	})
	logAIMetrics("food-macro", client.Metrics())

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		// Se a IA não retornou JSON válido, responda erro genérico
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	sendSuccess(ctx, parsed)
}

type ReplaceFoodRequest struct {
	Food   ReplaceFoodPayload `json:"food" binding:"required"`
	Reason string             `json:"reason"`
}

type ReplaceFoodPayload struct {
	Name     string `json:"name" binding:"required"`
	Weight   int    `json:"weight"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
}

var genderLabels = map[schemas.UserGenderType]string{
	schemas.Male:   "Masculino",
	schemas.Female: "Feminino",
}

var activityLabels = map[schemas.UserActivityLevel]string{
	schemas.NoActivity:       "Nenhuma atividade física",
	schemas.ModerateActivity: "Atividade física moderada",
	schemas.IntenseActivity:  "Atividade física intensa",
}

var goalLabels = map[schemas.UserGoal]string{
	schemas.LoseWeight:     "Perder peso",
	schemas.MaintainWeight: "Manter peso",
	schemas.GainWeight:     "Ganhar peso",
}

func buildUserProfile(user schemas.UserResponse) map[string]any {
	age := 0
	if !user.BirthDate.IsZero() {
		age = int(math.Floor(time.Since(user.BirthDate).Hours() / 8766))
	}

	return map[string]any{
		"age":                   age,
		"weight_kg":             user.Weight,
		"height_cm":             user.Height,
		"gender":                genderLabels[user.Gender],
		"activity_level":        activityLabels[user.ActivityLevel],
		"goal":                  goalLabels[user.Goal],
		"daily_calories_burned": user.CaloriesBurned,
		"allergies":             user.Allergies,
		"country":               user.Country,
	}
}

func ReplaceFoodHandler(ctx *gin.Context) {
	var req ReplaceFoodRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	user := GetAuthedUser(ctx)
	userProfile := buildUserProfile(user)

	aiContext := map[string]any{
		"user_profile": userProfile,
		"food_to_replace": map[string]any{
			"name":     req.Food.Name,
			"weight":   req.Food.Weight,
			"calories": req.Food.Calories,
			"protein":  req.Food.Protein,
			"carbs":    req.Food.Carbs,
			"fats":     req.Food.Fats,
		},
		"reason": req.Reason,
	}

	client := ai.NewClient(ai.ChatModel)
	contextJSON := ai.SerializeContext(aiContext)
	messages := ai.BuildMessagesFoodReplace(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.CallWithMaxTokens(ctx, messages, 800)
	})

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	historyID := saveAIHistory(user.ID, schemas.AIHistoryFoodReplace, req, userProfile, parsed,
		aiMetricsColumns("food-replace", client.Metrics()))

	// O id vai na resposta para o app registrar qual substituição o paciente
	// clicar (PUT /ai/history/:id/choice). Fica fora do que foi gravado em
	// output, pois é acrescentado depois de salvar.
	if response, ok := parsed.(map[string]any); ok && historyID != 0 {
		response["historyId"] = historyID
	}

	sendSuccess(ctx, parsed)
}

type CalorieEquivRequest struct {
	SourceFood CalorieEquivFood `json:"source_food" binding:"required"`
	TargetFood string           `json:"target_food" binding:"required"`
}

type CalorieEquivFood struct {
	Name     string `json:"name" binding:"required"`
	WeightG  int    `json:"weight_g" binding:"required"`
	Calories int    `json:"calories" binding:"required"`
}

func CalorieEquivHandler(ctx *gin.Context) {
	var req CalorieEquivRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	user := GetAuthedUser(ctx)
	userProfile := buildUserProfile(user)

	aiContext := map[string]any{
		"source_food": map[string]any{
			"name":     req.SourceFood.Name,
			"weight_g": req.SourceFood.WeightG,
			"calories": req.SourceFood.Calories,
		},
		"target_food_name": req.TargetFood,
	}

	client := ai.NewClient(ai.ChatModel)
	contextJSON := ai.SerializeContext(aiContext)
	messages := ai.BuildMessagesFoodCalorieEquiv(contextJSON)

	// A equivalência é uma conta (gramas = calorias de origem / kcal por grama
	// do alvo). Sem raciocínio o gpt-6-luna erra a divisão com frequência; com
	// "low" acerta, ao custo de alguns segundos. O limite folgado é para os
	// tokens de raciocínio, que contam nele.
	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.CallWithReasoning(ctx, messages, 2000, "low")
	})

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	saveAIHistory(user.ID, schemas.AIHistoryFoodCalorieEquiv, req, userProfile, parsed,
		aiMetricsColumns("food-calorie-equiv", client.Metrics()))

	sendSuccess(ctx, parsed)
}

type SuggestFoodRequest struct {
	Foods []string `json:"foods" binding:"required,min=2,max=10"`
}

func SuggestFoodHandler(ctx *gin.Context) {
	var req SuggestFoodRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload: foods must be an array with 2-10 items")
		return
	}

	user := GetAuthedUser(ctx)
	userProfile := buildUserProfile(user)

	aiContext := map[string]any{
		"user_profile": userProfile,
		"foods":        req.Foods,
	}

	client := ai.NewClient(ai.ChatModel)
	contextJSON := ai.SerializeContext(aiContext)
	messages := ai.BuildMessagesFoodSuggestion(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.CallWithMaxTokens(ctx, messages, 600)
	})

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	saveAIHistory(user.ID, schemas.AIHistoryFoodSuggestion, map[string]any{"foods": req.Foods}, userProfile, parsed,
		aiMetricsColumns("food-suggestion", client.Metrics()))

	sendSuccess(ctx, parsed)
}
