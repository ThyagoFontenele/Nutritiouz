package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ListPatientMealsHandler devolve as refeições que um paciente registrou num
// dia, para o nutricionista visualizar (somente leitura). A forma da resposta é
// a mesma de GET /meal, então o front reaproveita o mesmo tipo. A autorização é
// idêntica às demais rotas de paciente: o paciente precisa estar vinculado ao
// nutricionista autenticado, senão respondemos 404.
func ListPatientMealsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request ListMealsRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid query parameters")
		return
	}

	mealDay, err := resolveMealDay(request.Day)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid day format, use YYYY-MM-DD")
		return
	}

	responses, err := fetchDayMeals(patientID, mealDay.Format("2006-01-02"))
	if err != nil {
		logger.Errorf("error retrieving patient meals (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving meals")
		return
	}

	sendSuccess(ctx, responses)
}
