package handler

import (
	"errors"
	"math"
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// weightChangeInterval é a janela da trava: depois de alterar o peso, o
// paciente só pode alterá-lo de novo 7 dias corridos depois.
const weightChangeInterval = 7 * 24 * time.Hour

// weightHistoryLimit segue o teto das outras listagens (RNF-20). Com uma
// alteração por semana, 200 registros são quase quatro anos de histórico.
const weightHistoryLimit = 200

var errWeightChangeLocked = errors.New("weight can only be changed once a week")

// roundWeight deixa o peso com uma casa decimal, a precisão da coluna. Comparar
// o valor já arredondado evita que 83.46 e 83.5 contem como pesos diferentes.
func roundWeight(weight float64) float64 {
	return math.Round(weight*10) / 10
}

// nextWeightChangeAt devolve a partir de quando o peso pode mudar de novo, ou
// nil se já pode. Só a última alteração feita pelo paciente conta.
func nextWeightChangeAt(tx *gorm.DB, userID uint, now time.Time) (*time.Time, error) {
	var last schemas.UserWeightHistory

	err := tx.Table(tables.UserWeightHistory).
		Where("user_id = ? AND source = ?", userID, schemas.WeightEntryPatientUpdate).
		Order("created_at DESC, id DESC").
		Limit(1).
		Find(&last).Error
	if err != nil {
		return nil, err
	}

	if last.ID == 0 {
		return nil, nil
	}

	next := last.CreatedAt.Add(weightChangeInterval)
	if !next.After(now) {
		return nil, nil
	}

	return &next, nil
}

func recordWeight(tx *gorm.DB, userID uint, weight float64, source schemas.WeightEntrySource, at time.Time) error {
	entry := schemas.UserWeightHistory{
		UserID:    userID,
		Weight:    roundWeight(weight),
		Source:    source,
		CreatedAt: at,
	}

	return tx.Table(tables.UserWeightHistory).Create(&entry).Error
}

// listWeightHistory pega os registros mais recentes dentro do teto e os
// devolve em ordem cronológica, que é a ordem do gráfico.
func listWeightHistory(userID uint, now time.Time) (schemas.WeightHistoryResponse, error) {
	entries := []schemas.UserWeightHistory{}

	err := db.Table(tables.UserWeightHistory).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Limit(weightHistoryLimit).
		Find(&entries).Error
	if err != nil {
		return schemas.WeightHistoryResponse{}, err
	}

	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	next, err := nextWeightChangeAt(db, userID, now)
	if err != nil {
		return schemas.WeightHistoryResponse{}, err
	}

	return schemas.WeightHistoryResponse{Entries: entries, NextChangeAt: next}, nil
}

func ListMyWeightHistoryHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	history, err := listWeightHistory(authedUser.ID, services.GetCurrentTime())
	if err != nil {
		logger.Errorf("error listing weight history: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing weight history")
		return
	}

	sendSuccess(ctx, history)
}
