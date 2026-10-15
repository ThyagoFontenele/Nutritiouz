package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// parseMealType lê o :mealType da rota. Escreve a resposta de erro e devolve
// ok=false quando o tipo não é uma refeição válida.
func parseMealType(ctx *gin.Context) (schemas.MealType, bool) {
	value, err := strconv.ParseUint(ctx.Param("mealType"), 10, 8)
	mealType := schemas.MealType(value)
	if err != nil || mealType < schemas.MealTypeBreakfast || mealType > schemas.MealTypeDinner {
		sendError(ctx, http.StatusBadRequest, "invalid meal type")
		return 0, false
	}
	return mealType, true
}

// normalizeMealNote tira os espaços das pontas e confere o tamanho. Só espaços
// vira texto vazio, que quer dizer "sem anotação".
func normalizeMealNote(notes string) (string, error) {
	notes = strings.TrimSpace(notes)
	if utf8.RuneCountInString(notes) > schemas.MealNoteMaxLength {
		return "", fmt.Errorf("notes must have at most %d characters", schemas.MealNoteMaxLength)
	}
	return notes, nil
}

// loadMealNotes lê as anotações do paciente, ordenadas por refeição. Nunca
// devolve nil, para serializar como [].
func loadMealNotes(patientID uint) ([]schemas.MealNoteDTO, error) {
	notes := make([]schemas.MealNoteDTO, 0)
	err := db.Table(tables.PatientMealNote).
		Select("meal_type, notes").
		Where("patient_id = ?", patientID).
		Order("meal_type").
		Scan(&notes).Error
	return notes, err
}

// saveMealNote grava a anotação de uma refeição. Texto vazio apaga a linha: a
// refeição fica sem anotação e o ícone some do app do paciente.
func saveMealNote(nutritionistID, patientID uint, mealType schemas.MealType, notes string) error {
	if notes == "" {
		return db.Table(tables.PatientMealNote).
			Where("patient_id = ? AND meal_type = ?", patientID, mealType).
			Delete(&schemas.PatientMealNote{}).Error
	}

	row := schemas.PatientMealNote{
		PatientID:      patientID,
		MealType:       mealType,
		NutritionistID: nutritionistID,
		Notes:          notes,
		UpdatedAt:      time.Now().UTC(),
	}
	return db.Table(tables.PatientMealNote).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&row).Error
}

// deleteMealNotes apaga as anotações que o nutricionista deu ao paciente. Roda
// dentro da transação do desvínculo, como deleteNutritionGoals.
func deleteMealNotes(tx *gorm.DB, nutritionistID, patientID uint) error {
	return tx.Table(tables.PatientMealNote).
		Where("nutritionist_id = ? AND patient_id = ?", nutritionistID, patientID).
		Delete(&schemas.PatientMealNote{}).Error
}

func ListPatientMealNotesHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	notes, err := loadMealNotes(patientID)
	if err != nil {
		logger.Errorf("error loading patient meal notes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading meal notes")
		return
	}

	sendSuccess(ctx, notes)
}

func UpdatePatientMealNoteHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	mealType, ok := parseMealType(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request schemas.MealNoteRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	notes, err := normalizeMealNote(request.Notes)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := saveMealNote(nutritionist.ID, patientID, mealType, notes); err != nil {
		logger.Errorf("error saving patient meal note: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving meal note")
		return
	}

	sendSuccess(ctx, schemas.MealNoteDTO{MealType: mealType, Notes: notes})
}

// ListMyMealNotesHandler devolve ao paciente as anotações do nutricionista. Elas
// saem no desvínculo, então não precisa conferir o vínculo aqui.
func ListMyMealNotesHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	notes, err := loadMealNotes(user.ID)
	if err != nil {
		logger.Errorf("error loading meal notes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading meal notes")
		return
	}

	sendSuccess(ctx, notes)
}
