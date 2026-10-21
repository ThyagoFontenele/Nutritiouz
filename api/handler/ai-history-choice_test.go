package handler

import (
	"errors"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// newReplaceInteraction grava uma substituição com três itens para o paciente
// da fixture e devolve o id. Sai junto com o paciente, por ON DELETE CASCADE.
func newReplaceInteraction(t *testing.T, f fixture) uint {
	t.Helper()

	row := schemas.UserAiHistory{
		UserID:    f.patientID,
		Type:      schemas.AIHistoryFoodReplace,
		Input:     `{"food":{"name":"arroz"}}`,
		Output:    `{"substitutions":[{"name":"a"},{"name":"b"},{"name":"c"}],"explanation":"x"}`,
		CreatedAt: time.Now().UTC(),
	}
	if err := db.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
		t.Fatalf("criando substituição: %v", err)
	}
	return row.ID
}

func chosenIndexOf(t *testing.T, historyID uint) *int {
	t.Helper()

	var row schemas.UserAiHistory
	if err := db.Table(tables.UserAiHistory).Where("id = ?", historyID).First(&row).Error; err != nil {
		t.Fatalf("lendo interação: %v", err)
	}
	return row.ChosenItemIndex
}

func TestChooseAiHistoryItem_SavesAndReplacesChoice(t *testing.T) {
	f := newFixture(t, 0)
	id := newReplaceInteraction(t, f)

	if err := chooseAiHistoryItem(f.patientID, id, 2); err != nil {
		t.Fatalf("escolhendo item 2: %v", err)
	}
	if got := chosenIndexOf(t, id); got == nil || *got != 2 {
		t.Fatalf("esperava índice 2 gravado, veio %v", got)
	}

	// Um clique novo substitui o anterior.
	if err := chooseAiHistoryItem(f.patientID, id, 0); err != nil {
		t.Fatalf("trocando para item 0: %v", err)
	}
	if got := chosenIndexOf(t, id); got == nil || *got != 0 {
		t.Fatalf("esperava índice 0 gravado, veio %v", got)
	}

	// A entrada normalizada, que as duas telas recebem, expõe o índice.
	var row schemas.UserAiHistory
	if err := db.Table(tables.UserAiHistory).Where("id = ?", id).First(&row).Error; err != nil {
		t.Fatalf("lendo interação: %v", err)
	}
	entry, ok := mapAiHistoryRow(row)
	if !ok {
		t.Fatalf("interação %d não mapeou", id)
	}
	if entry.ChosenItemIndex == nil || *entry.ChosenItemIndex != 0 {
		t.Fatalf("esperava chosenItemIndex 0 na entrada, veio %v", entry.ChosenItemIndex)
	}
}

func TestChooseAiHistoryItem_Rejections(t *testing.T) {
	f := newFixture(t, 1) // uma sugestão, que não aceita escolha
	id := newReplaceInteraction(t, f)

	if err := chooseAiHistoryItem(f.patientID, id, 3); !errors.Is(err, errAiHistoryBadIndex) {
		t.Fatalf("índice fora da resposta: esperava errAiHistoryBadIndex, veio %v", err)
	}
	if err := chooseAiHistoryItem(f.patientID, id, -1); !errors.Is(err, errAiHistoryBadIndex) {
		t.Fatalf("índice negativo: esperava errAiHistoryBadIndex, veio %v", err)
	}
	if err := chooseAiHistoryItem(f.patientID, f.historyIDs[0], 0); !errors.Is(err, errAiHistoryNotChosable) {
		t.Fatalf("sugestão: esperava errAiHistoryNotChosable, veio %v", err)
	}
	if err := chooseAiHistoryItem(f.patientID+1_000_000, id, 0); !errors.Is(err, errAiHistoryNotFound) {
		t.Fatalf("outro paciente: esperava errAiHistoryNotFound, veio %v", err)
	}
	if got := chosenIndexOf(t, id); got != nil {
		t.Fatalf("nenhuma rejeição deveria gravar, mas veio %v", *got)
	}
}
