package handler

import (
	"strings"
	"testing"

	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Testes das anotações por refeição. A normalização é pura; os demais
// reaproveitam o TestMain, o requireDB e o newFixture de
// ai-feedback-handler_test.go.

func TestNormalizeMealNoteTrims(t *testing.T) {
	notes, err := normalizeMealNote("  100g de proteína;\n60g de arroz  \n")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if notes != "100g de proteína;\n60g de arroz" {
		t.Errorf("notes = %q, esperado sem os espaços das pontas", notes)
	}

	blank, err := normalizeMealNote(" \n\t ")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if blank != "" {
		t.Errorf("só espaços deveria virar vazio, veio %q", blank)
	}
}

func TestNormalizeMealNoteCountsCharactersNotBytes(t *testing.T) {
	// "é" ocupa 2 bytes: o limite é de caracteres, como o maxlength do front.
	atLimit := strings.Repeat("é", schemas.MealNoteMaxLength)
	if _, err := normalizeMealNote(atLimit); err != nil {
		t.Errorf("%d caracteres deveriam passar: %v", schemas.MealNoteMaxLength, err)
	}

	if _, err := normalizeMealNote(atLimit + "a"); err == nil {
		t.Error("esperava erro acima do limite")
	}
}

func TestLoadMealNotesWithoutRowsIsEmpty(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	notes, err := loadMealNotes(f.patientID)
	if err != nil {
		t.Fatalf("lendo anotações: %v", err)
	}
	if notes == nil || len(notes) != 0 {
		t.Errorf("esperava [], veio %#v", notes)
	}
}

func TestSaveMealNoteUpsertsAndRemoves(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	if err := saveMealNote(f.nutritionistID, f.patientID, schemas.MealTypeDinner, "Legumes à vontade"); err != nil {
		t.Fatalf("salvando jantar: %v", err)
	}
	if err := saveMealNote(f.nutritionistID, f.patientID, schemas.MealTypeLunch, "100g de proteína"); err != nil {
		t.Fatalf("salvando almoço: %v", err)
	}
	// Segundo save da mesma refeição troca o texto, sem criar outra linha.
	if err := saveMealNote(f.nutritionistID, f.patientID, schemas.MealTypeLunch, "120g de proteína"); err != nil {
		t.Fatalf("salvando almoço de novo: %v", err)
	}

	notes, err := loadMealNotes(f.patientID)
	if err != nil {
		t.Fatalf("lendo anotações: %v", err)
	}
	want := []schemas.MealNoteDTO{
		{MealType: schemas.MealTypeLunch, Notes: "120g de proteína"},
		{MealType: schemas.MealTypeDinner, Notes: "Legumes à vontade"},
	}
	if len(notes) != len(want) || notes[0] != want[0] || notes[1] != want[1] {
		t.Errorf("anotações = %+v, esperado %+v", notes, want)
	}

	// Texto vazio remove só a anotação daquela refeição.
	if err := saveMealNote(f.nutritionistID, f.patientID, schemas.MealTypeLunch, ""); err != nil {
		t.Fatalf("removendo almoço: %v", err)
	}

	notes, err = loadMealNotes(f.patientID)
	if err != nil {
		t.Fatalf("lendo anotações: %v", err)
	}
	if len(notes) != 1 || notes[0] != want[1] {
		t.Errorf("anotações = %+v, esperado só o jantar", notes)
	}
}

func TestUnlinkPatientDeletesMealNotes(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	if err := saveMealNote(f.nutritionistID, f.patientID, schemas.MealTypeBreakfast, "2 ovos e 1 fruta"); err != nil {
		t.Fatalf("salvando anotação: %v", err)
	}

	if err := unlinkPatient(f.nutritionistID, f.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}

	after, err := loadMealNotes(f.patientID)
	if err != nil {
		t.Fatalf("lendo anotações: %v", err)
	}
	if len(after) != 0 {
		t.Errorf("anotações deveriam sair com o desvínculo, veio %+v", after)
	}
}
