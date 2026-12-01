package handler

import (
	"encoding/json"
	"errors"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Quanto tempo o paciente tem para salvar o resultado de uma análise por foto
// ou por descrição antes de o rascunho deixar de valer. A revisão é feita na
// hora; o prazo só evita que rascunhos descartados fiquem para sempre.
const aiDraftTTL = 24 * time.Hour

// saveAIDraft guarda a análise da IA até o paciente salvar o resultado e
// devolve o id do rascunho, ou 0 quando a gravação falhou. Como em
// saveAIHistory, a falha é só logada: a análise chega ao paciente de qualquer
// jeito, só não vai para o histórico.
//
// Aproveita para apagar os rascunhos vencidos do mesmo paciente: quem descarta
// a revisão não avisa o servidor.
func saveAIDraft(userID uint, t schemas.AIHistoryType, input any, output any, metrics schemas.AiCallMetrics) uint {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		logger.Errorf("ai draft: marshal input: %v", err)
		return 0
	}
	outputJSON, err := json.Marshal(output)
	if err != nil {
		logger.Errorf("ai draft: marshal output: %v", err)
		return 0
	}

	now := time.Now().UTC()

	if err := db.Table(tables.UserAiDraft).
		Where("user_id = ? AND created_at < ?", userID, now.Add(-aiDraftTTL)).
		Delete(&schemas.UserAiDraft{}).Error; err != nil {
		logger.Errorf("ai draft: cleanup failed (user=%d): %v", userID, err)
	}

	row := schemas.UserAiDraft{
		UserID:        userID,
		Type:          t,
		Input:         string(inputJSON),
		Output:        string(outputJSON),
		AiCallMetrics: metrics,
		CreatedAt:     now,
	}
	if err := db.Table(tables.UserAiDraft).Create(&row).Error; err != nil {
		logger.Errorf("ai draft: insert failed (user=%d type=%d): %v", userID, t, err)
		return 0
	}
	return row.ID
}

// promoteAIDraft transforma o rascunho em interação do histórico, dentro da
// transação que registra os alimentos: ou os dois ficam, ou nenhum. A entrada
// do rascunho ganha onde o paciente registrou (refeição e dia) e o que ele de
// fato salvou depois de revisar; a resposta da IA vai como foi gravada na
// análise. O rascunho é apagado, então o mesmo resultado não entra duas vezes.
//
// Devolve false sem erro quando o rascunho não existe, é de outro paciente ou
// venceu: o registro da refeição não pode falhar por causa do histórico.
func promoteAIDraft(tx *gorm.DB, userID, draftID uint, mealType schemas.MealType, day string, registered []NewBatchFoodItem) (bool, error) {
	now := time.Now().UTC()

	var draft schemas.UserAiDraft
	err := tx.Table(tables.UserAiDraft).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND user_id = ? AND created_at >= ?", draftID, userID, now.Add(-aiDraftTTL)).
		First(&draft).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warningf("ai draft: %d not found for user %d, meal saved without history", draftID, userID)
		return false, nil
	}
	if err != nil {
		return false, err
	}

	input := map[string]any{}
	if err := json.Unmarshal([]byte(draft.Input), &input); err != nil || input == nil {
		input = map[string]any{}
	}
	input["mealType"] = mealType
	input["day"] = day
	input["registered"] = registered

	inputJSON, err := json.Marshal(input)
	if err != nil {
		return false, err
	}

	row := schemas.UserAiHistory{
		UserID: userID,
		Type:   draft.Type,
		Input:  string(inputJSON),
		Output: draft.Output,
		// As métricas são as da análise, feita quando o rascunho foi criado.
		AiCallMetrics: draft.AiCallMetrics,
		// A interação entra no histórico agora, ao salvar. É essa data que conta
		// para o badge de novidades do nutricionista.
		CreatedAt: now,
	}
	if err := tx.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
		return false, err
	}

	if err := tx.Table(tables.UserAiDraft).Where("id = ?", draft.ID).Delete(&schemas.UserAiDraft{}).Error; err != nil {
		return false, err
	}

	return true, nil
}
