package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// saveAIHistory grava a interação e devolve o id da linha, ou 0 quando a
// gravação falhou. A falha é só logada: a resposta da IA já existe e deve chegar
// ao paciente de qualquer jeito.
func saveAIHistory(userID uint, t schemas.AIHistoryType, input any, userContext any, output any) uint {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		logger.Errorf("ai history: marshal input: %v", err)
		return 0
	}
	contextJSON, err := json.Marshal(userContext)
	if err != nil {
		logger.Errorf("ai history: marshal user_context: %v", err)
		return 0
	}
	outputJSON, err := json.Marshal(output)
	if err != nil {
		logger.Errorf("ai history: marshal output: %v", err)
		return 0
	}

	row := schemas.UserAiHistory{
		UserID:      userID,
		Type:        t,
		Input:       string(inputJSON),
		UserContext: string(contextJSON),
		Output:      string(outputJSON),
		CreatedAt:   time.Now().UTC(),
	}

	if err := db.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
		logger.Errorf("ai history: insert failed (user=%d type=%d): %v", userID, t, err)
		return 0
	}

	// A interação nova vira badge na listagem e na aba Histórico de IA do
	// nutricionista, se ele estiver com alguma dessas telas aberta.
	notifyPatientActivity(userID)

	return row.ID
}

var (
	errAiHistoryNotFound    = errors.New("ai history not found")
	errAiHistoryNotChosable = errors.New("only food replacements take a choice")
	errAiHistoryBadIndex    = errors.New("item index out of range")
)

// chooseAiHistoryItem registra qual das substituições sugeridas o paciente
// clicou. Só vale para a própria interação do paciente, só para substituição e
// só para um índice que exista na resposta gravada. Clicar de novo troca a
// escolha: o que fica é o último clique.
func chooseAiHistoryItem(userID, historyID uint, index int) error {
	var row schemas.UserAiHistory
	err := db.Table(tables.UserAiHistory).
		Where("id = ? AND user_id = ?", historyID, userID).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errAiHistoryNotFound
	}
	if err != nil {
		return err
	}

	if row.Type != schemas.AIHistoryFoodReplace {
		return errAiHistoryNotChosable
	}

	var out aiReplaceOutput
	if err := json.Unmarshal([]byte(row.Output), &out); err != nil {
		return err
	}
	if index < 0 || index >= len(out.Substitutions) {
		return errAiHistoryBadIndex
	}

	return db.Table(tables.UserAiHistory).
		Where("id = ?", historyID).
		Update("chosen_item_index", index).Error
}

type chooseAiHistoryItemRequest struct {
	// Índice (base 0) do item na ordem em que a IA devolveu. Ponteiro para
	// distinguir 0 de ausente.
	ItemIndex *int `json:"itemIndex" binding:"required"`
}

// ChooseAiHistoryItemHandler: PUT /ai/history/:id/choice — o paciente marca
// qual substituição sugerida ele escolheu.
func ChooseAiHistoryItemHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	historyID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || historyID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid history id")
		return
	}

	var req chooseAiHistoryItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil || req.ItemIndex == nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	switch err := chooseAiHistoryItem(user.ID, uint(historyID), *req.ItemIndex); {
	case err == nil:
		ctx.Status(http.StatusNoContent)
	case errors.Is(err, errAiHistoryNotFound):
		sendError(ctx, http.StatusNotFound, "ai history not found")
	case errors.Is(err, errAiHistoryNotChosable), errors.Is(err, errAiHistoryBadIndex):
		sendError(ctx, http.StatusBadRequest, err.Error())
	default:
		logger.Errorf("ai history: choose item (user=%d id=%d): %v", user.ID, historyID, err)
		sendError(ctx, http.StatusInternalServerError, "error saving choice")
	}
}
