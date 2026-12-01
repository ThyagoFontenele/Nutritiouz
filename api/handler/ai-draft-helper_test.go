package handler

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Registro por foto e por descrição no histórico de IA: a análise fica num
// rascunho e só vira interação quando o paciente salva o resultado. Reusa o
// newMealFixture de meal-handler_test.go; rascunhos e interações saem com o
// usuário, por ON DELETE CASCADE.

func newDraftBatchRequest(f mealFixture, draftID uint) AddNewFoodsToMealRequest {
	unique := time.Now().UnixNano()
	return AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeLunch,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{
			{Name: fmt.Sprintf("Arroz rascunho %d", unique), Weight: 150, Calories: 190, Protein: 4, Carbs: 42, Fats: 0, Quantity: 2},
		},
		AiDraftID: draftID,
	}
}

func historyRowsOf(t *testing.T, userID uint) []schemas.UserAiHistory {
	t.Helper()
	var rows []schemas.UserAiHistory
	if err := db.Table(tables.UserAiHistory).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		t.Fatalf("lendo histórico: %v", err)
	}
	return rows
}

func draftExists(t *testing.T, draftID uint) bool {
	t.Helper()
	var count int64
	if err := db.Table(tables.UserAiDraft).Where("id = ?", draftID).Count(&count).Error; err != nil {
		t.Fatalf("lendo rascunho: %v", err)
	}
	return count > 0
}

func TestFoodBatchDraftEntersHistoryOnlyWhenSaved(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	analysis := FoodPhotoResponse{
		Foods:       []FoodPhotoFood{{Name: "Arroz branco", Weight: 150, Calories: 190, Protein: 4, Carbs: 42}},
		Explanation: "Arroz.",
	}
	metrics := aiMetricsColumns("test", ai.Metrics{Model: "gpt-6-luna-test", PromptVersion: ai.PromptVersion,
		InputTokens: 120, OutputTokens: 80, Latency: 1500 * time.Millisecond, Attempts: 2})
	draftID := saveAIDraft(f.userID, schemas.AIHistoryFoodText, map[string]any{"text": "comi arroz"}, analysis, metrics)
	if draftID == 0 {
		t.Fatal("rascunho não foi gravado")
	}

	// Analisar não basta: sem salvar, nada aparece no histórico.
	if rows := historyRowsOf(t, f.userID); len(rows) != 0 {
		t.Fatalf("esperava histórico vazio antes de salvar, veio %d linha(s)", len(rows))
	}

	response, err := saveNewMealFoods(f.userID, newDraftBatchRequest(f, draftID))
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)

	rows := historyRowsOf(t, f.userID)
	if len(rows) != 1 {
		t.Fatalf("esperava 1 interação depois de salvar, veio %d", len(rows))
	}
	row := rows[0]
	if row.Type != schemas.AIHistoryFoodText {
		t.Fatalf("esperava type %d, veio %d", schemas.AIHistoryFoodText, row.Type)
	}
	if draftExists(t, draftID) {
		t.Fatal("o rascunho deveria ter sido apagado ao salvar")
	}
	// As métricas da análise passam do rascunho ao histórico.
	if row.Model == nil || *row.Model != "gpt-6-luna-test" || row.PromptVersion == nil || *row.PromptVersion != ai.PromptVersion ||
		row.InputTokens == nil || *row.InputTokens != 120 || row.OutputTokens == nil || *row.OutputTokens != 80 ||
		row.LatencyMs == nil || *row.LatencyMs != 1500 || row.Attempts == nil || *row.Attempts != 2 {
		t.Fatalf("métricas não chegaram ao histórico: %+v", row.AiCallMetrics)
	}

	var input struct {
		Text       string             `json:"text"`
		MealType   schemas.MealType   `json:"mealType"`
		Day        string             `json:"day"`
		Registered []NewBatchFoodItem `json:"registered"`
	}
	if err := json.Unmarshal([]byte(row.Input), &input); err != nil {
		t.Fatalf("input inválido: %v", err)
	}
	if input.Text != "comi arroz" || input.MealType != schemas.MealTypeLunch || input.Day != f.day.Format("2006-01-02") {
		t.Fatalf("input inesperado: %+v", input)
	}
	if len(input.Registered) != 1 || input.Registered[0].Quantity != 2 {
		t.Fatalf("esperava o alimento salvo com quantidade 2, veio %+v", input.Registered)
	}

	// A resposta mostrada é a da análise, não o que o paciente salvou.
	entry, ok := mapAiHistoryRow(row)
	if !ok {
		t.Fatal("interação não mapeou")
	}
	if entry.Explanation != "Arroz." || len(entry.Items) != 1 || entry.Items[0].Name != "Arroz branco" {
		t.Fatalf("entrada inesperada: %+v", entry)
	}

	// O mesmo rascunho não entra duas vezes, e salvar de novo não falha.
	response, err = saveNewMealFoods(f.userID, newDraftBatchRequest(f, draftID))
	if err != nil {
		t.Fatalf("salvando de novo com o rascunho já usado: %v", err)
	}
	cleanupFoods(t, f, response.Foods)
	if rows := historyRowsOf(t, f.userID); len(rows) != 1 {
		t.Fatalf("esperava continuar com 1 interação, veio %d", len(rows))
	}
}

func TestFoodBatchDraftIgnoresOtherUserAndExpired(t *testing.T) {
	requireDB(t)
	owner := newMealFixture(t)
	other := newMealFixture(t)

	analysis := FoodPhotoResponse{Foods: []FoodPhotoFood{{Name: "Feijão", Weight: 100, Calories: 76}}}

	// Rascunho de outro paciente: o registro funciona, mas nada vai ao histórico
	// de ninguém e o rascunho continua com o dono.
	draftID := saveAIDraft(owner.userID, schemas.AIHistoryFoodPhoto, map[string]any{}, analysis, schemas.AiCallMetrics{})
	response, err := saveNewMealFoods(other.userID, newDraftBatchRequest(other, draftID))
	if err != nil {
		t.Fatalf("saveNewMealFoods com rascunho alheio: %v", err)
	}
	cleanupFoods(t, other, response.Foods)
	if rows := historyRowsOf(t, other.userID); len(rows) != 0 {
		t.Fatalf("rascunho alheio entrou no histórico: %d linha(s)", len(rows))
	}
	if !draftExists(t, draftID) {
		t.Fatal("o rascunho do dono não deveria ter sido apagado")
	}

	// Rascunho vencido: também não entra.
	expired := time.Now().UTC().Add(-aiDraftTTL - time.Minute)
	if err := db.Table(tables.UserAiDraft).Where("id = ?", draftID).Update("created_at", expired).Error; err != nil {
		t.Fatalf("envelhecendo rascunho: %v", err)
	}
	response, err = saveNewMealFoods(owner.userID, newDraftBatchRequest(owner, draftID))
	if err != nil {
		t.Fatalf("saveNewMealFoods com rascunho vencido: %v", err)
	}
	cleanupFoods(t, owner, response.Foods)
	if rows := historyRowsOf(t, owner.userID); len(rows) != 0 {
		t.Fatalf("rascunho vencido entrou no histórico: %d linha(s)", len(rows))
	}

	// A próxima análise do dono apaga o vencido.
	saveAIDraft(owner.userID, schemas.AIHistoryFoodPhoto, map[string]any{}, analysis, schemas.AiCallMetrics{})
	if draftExists(t, draftID) {
		t.Fatal("o rascunho vencido deveria ter sido apagado na análise seguinte")
	}
}

// A primeira versão do registro por foto gravava o prato como um só alimento,
// sem a lista e sem refeição; a linha continua aparecendo, com esse item.
func TestMapAiHistoryRowLegacyFoodPhoto(t *testing.T) {
	row := schemas.UserAiHistory{
		ID:     1,
		Type:   schemas.AIHistoryFoodPhoto,
		Input:  `{"source":"photo"}`,
		Output: `{"name":"Arroz e feijão","weight":400,"calories":700,"explanation":"Prato feito."}`,
	}
	entry, ok := mapAiHistoryRow(row)
	if !ok {
		t.Fatal("linha antiga não mapeou")
	}
	if entry.Explanation != "Prato feito." || len(entry.Items) != 1 || entry.Items[0].Name != "Arroz e feijão" {
		t.Fatalf("entrada inesperada: %+v", entry)
	}
}
