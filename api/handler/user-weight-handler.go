package handler

import (
	"errors"
	"math"
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// weightHistoryLimit segue o teto das outras listagens (RNF-22). Com no máximo
// um registro por dia, 200 registros cobrem meses de pesagens diárias.
const weightHistoryLimit = 200

// brasiliaOffset é o mesmo deslocamento que o diário usa para decidir "hoje"
// (RN-19): o dia do registro de peso vira à meia-noite de Brasília, não à de UTC.
const brasiliaOffset = -3 * time.Hour

// roundWeight deixa o peso com uma casa decimal, a precisão da coluna. Comparar
// o valor já arredondado evita que 83.46 e 83.5 contem como pesos diferentes.
func roundWeight(weight float64) float64 {
	return math.Round(weight*10) / 10
}

// dayBounds devolve, em UTC, o início e o fim do dia de Brasília que contém now.
func dayBounds(now time.Time) (time.Time, time.Time) {
	local := now.Add(brasiliaOffset)
	start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC).Add(-brasiliaOffset)
	return start, start.Add(24 * time.Hour)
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

// saveDailyWeight guarda no máximo um registro de peso por dia: a primeira
// alteração do dia cria o registro e as seguintes só o atualizam, com o peso e
// a hora mais recentes. O registro mantém a origem: corrigir no mesmo dia o peso
// do cadastro continua sendo o peso inicial.
//
// Quem chama deve ter travado a linha do usuário (FOR UPDATE) na mesma
// transação; é isso que impede dois saves simultâneos de criarem dois registros.
func saveDailyWeight(tx *gorm.DB, userID uint, weight float64, now time.Time) error {
	start, end := dayBounds(now)

	var today schemas.UserWeightHistory
	err := tx.Table(tables.UserWeightHistory).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, start, end).
		Order("created_at DESC, id DESC").
		Limit(1).
		Find(&today).Error
	if err != nil {
		return err
	}

	if today.ID == 0 {
		return recordWeight(tx, userID, weight, schemas.WeightEntryPatientUpdate, now)
	}

	return tx.Table(tables.UserWeightHistory).
		Where("id = ?", today.ID).
		Updates(map[string]any{"weight": roundWeight(weight), "created_at": now}).Error
}

// applyWeightUpdate é o caminho do "Atualizar peso" do histórico: muda só o peso
// e a meta calórica recalculada pelo cliente, sem reenviar o perfil inteiro.
func applyWeightUpdate(userID uint, request validators.UpdateWeightRequest, now time.Time) (schemas.User, error) {
	user := schemas.User{}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.User).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&user, userID).Error; err != nil {
			return err
		}

		weight := roundWeight(request.Weight)
		weightChanged := weight != user.Weight

		user.Weight = weight
		if request.CaloriesBurned > 0 {
			user.CaloriesBurned = request.CaloriesBurned
		}

		if err := tx.Table(tables.User).Save(&user).Error; err != nil {
			return err
		}

		if weightChanged {
			return saveDailyWeight(tx, userID, weight, now)
		}

		return nil
	})

	return user, err
}

// listWeightHistory pega os registros mais recentes dentro do teto e os
// devolve em ordem cronológica, que é a ordem do gráfico.
func listWeightHistory(userID uint) (schemas.WeightHistoryResponse, error) {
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

	return schemas.WeightHistoryResponse{Entries: entries}, nil
}

func ListMyWeightHistoryHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	history, err := listWeightHistory(authedUser.ID)
	if err != nil {
		logger.Errorf("error listing weight history: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing weight history")
		return
	}

	sendSuccess(ctx, history)
}

// ListPatientWeightHistoryHandler devolve o histórico de peso de um paciente
// para o nutricionista (somente leitura), no mesmo formato de
// GET /user/weight-history. Paciente não vinculado responde 404.
func ListPatientWeightHistoryHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	history, err := listWeightHistory(patientID)
	if err != nil {
		logger.Errorf("error listing patient weight history (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing weight history")
		return
	}

	sendSuccess(ctx, history)
}

func UpdateMyWeightHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)
	if authedUser.ID == 0 {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	request := validators.UpdateWeightRequest{}
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := request.Validate(); err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	user, err := applyWeightUpdate(authedUser.ID, request, services.GetCurrentTime())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			sendError(ctx, http.StatusNotFound, "user not found")
			return
		}

		logger.Errorf("error updating weight: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating weight")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}
