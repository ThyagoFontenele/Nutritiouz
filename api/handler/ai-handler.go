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
	client := ai.NewClient("gpt-4.1-mini")

	contextJSON := ai.SerializeContext(payload)
	messages := ai.BuildMessagesFoodMacro(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.Call(ctx, messages)
	})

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
	Weight   int    `json:"weight" binding:"required"`
	Calories int    `json:"calories" binding:"required"`
	Protein  int    `json:"protein" binding:"required"`
	Carbs    int    `json:"carbs" binding:"required"`
	Fats     int    `json:"fats" binding:"required"`
}

var genderLabels = map[schemas.UserGenderType]string{
	schemas.Male:   "Masculino",
	schemas.Female: "Feminino",
}

var activityLabels = map[schemas.UserActivityLevel]string{
	schemas.Sedentary:        "Sedentário",
	schemas.LightlyActive:    "Levemente ativo",
	schemas.ModeratelyActive: "Moderadamente ativo",
	schemas.VeryActive:       "Muito ativo",
}

var goalLabels = map[schemas.UserGoal]string{
	schemas.LoseWeight:     "Perder peso",
	schemas.MaintainWeight: "Manter peso",
	schemas.GainWeight:     "Ganhar peso",
}

func ReplaceFoodHandler(ctx *gin.Context) {
	var req ReplaceFoodRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	user := GetAuthedUser(ctx)

	age := 0
	if !user.BirthDate.IsZero() {
		age = int(math.Floor(time.Since(user.BirthDate).Hours() / 8766))
	}

	aiContext := map[string]any{
		"user_profile": map[string]any{
			"age":                  age,
			"weight_kg":            user.Weight,
			"height_cm":            user.Height,
			"gender":               genderLabels[user.Gender],
			"activity_level":       activityLabels[user.ActivityLevel],
			"goal":                 goalLabels[user.Goal],
			"daily_calorie_target": user.CaloriesTarget,
			"allergies":            user.Allergies,
			"preferences":          user.Preferences,
			"country":              user.Country,
		},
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

	client := ai.NewClient("gpt-4.1-mini")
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

	sendSuccess(ctx, parsed)
}
