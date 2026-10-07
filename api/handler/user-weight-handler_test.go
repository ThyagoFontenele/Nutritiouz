package handler

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
)

// Testes da trava semanal do peso. Reaproveitam o TestMain e o requireDB de
// ai-feedback-handler_test.go. Rodam contra o banco porque a regra depende do
// histórico gravado e da transação do applyUserUpdate.

// newWeightUser cria um paciente descartável com o peso dado. O histórico dele
// sai junto por ON DELETE CASCADE.
func newWeightUser(t *testing.T, weight float64) schemas.User {
	t.Helper()

	user := schemas.User{
		Name:           "Paciente Peso",
		Email:          fmt.Sprintf("peso-%d@test.local", time.Now().UnixNano()),
		Password:       "x",
		Height:         170,
		Weight:         weight,
		Gender:         schemas.Male,
		ActivityLevel:  schemas.ModerateActivity,
		Goal:           schemas.LoseWeight,
		DietType:       schemas.Traditional,
		CaloriesBurned: 2000,
		Country:        "Brasil",
		BirthDate:      time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:      time.Now().UTC(),
	}
	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		t.Fatalf("criando paciente: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.User).Where("id = ?", user.ID).Delete(&schemas.User{})
	})

	return user
}

// updateRequest repete o perfil do usuário trocando só o peso, como a tela de
// edição faz quando o paciente mexe apenas nesse campo.
func updateRequest(user schemas.User, weight float64) validators.UpdateUserRequest {
	return validators.UpdateUserRequest{
		Name:           user.Name,
		Email:          user.Email,
		Height:         user.Height,
		Weight:         weight,
		Gender:         user.Gender,
		CaloriesBurned: user.CaloriesBurned,
		ActivityLevel:  user.ActivityLevel,
		DietType:       user.DietType,
		Goal:           user.Goal,
		BirthDate:      user.BirthDate.Format(time.RFC3339),
	}
}

func countWeightEntries(t *testing.T, userID uint, source schemas.WeightEntrySource) int64 {
	t.Helper()

	var count int64
	if err := db.Table(tables.UserWeightHistory).
		Where("user_id = ? AND source = ?", userID, source).
		Count(&count).Error; err != nil {
		t.Fatalf("contando histórico: %v", err)
	}
	return count
}

func loadWeight(t *testing.T, userID uint) float64 {
	t.Helper()

	var user schemas.User
	if err := db.Table(tables.User).First(&user, userID).Error; err != nil {
		t.Fatalf("lendo usuário: %v", err)
	}
	return user.Weight
}

func insertWeightEntry(t *testing.T, userID uint, weight float64, source schemas.WeightEntrySource, at time.Time) {
	t.Helper()

	if err := recordWeight(db, userID, weight, source, at); err != nil {
		t.Fatalf("gravando histórico: %v", err)
	}
}

func TestApplyUserUpdateSameWeightRecordsNothing(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	request := updateRequest(user, 80)
	request.Name = "Nome Novo"

	updated, err := applyUserUpdate(user.ID, request, time.Now().UTC())
	if err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}

	if updated.Name != "Nome Novo" {
		t.Errorf("nome = %q, esperado o novo", updated.Name)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 0 {
		t.Errorf("registros = %d, esperado 0 para o mesmo peso", n)
	}
}

func TestApplyUserUpdateRecordsChangeAndLocksForAWeek(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 79.5), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}

	if w := loadWeight(t, user.ID); w != 79.5 {
		t.Errorf("peso = %v, esperado 79.5", w)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 1 {
		t.Fatalf("registros = %d, esperado 1", n)
	}

	next, err := nextWeightChangeAt(db, user.ID, now)
	if err != nil {
		t.Fatalf("nextWeightChangeAt: %v", err)
	}
	if next == nil {
		t.Fatal("trava não ativada depois da alteração")
	}
	// datetime não guarda fração de segundo, daí a folga.
	if diff := next.Sub(now.Add(weightChangeInterval)); math.Abs(diff.Seconds()) > 2 {
		t.Errorf("próxima alteração em %v, esperado ~%v", next, now.Add(weightChangeInterval))
	}
}

func TestApplyUserUpdateRejectsSecondChangeWithinAWeek(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 79), now); err != nil {
		t.Fatalf("primeira alteração: %v", err)
	}

	_, err := applyUserUpdate(user.ID, updateRequest(user, 78), now.Add(6*24*time.Hour))
	if !errors.Is(err, errWeightChangeLocked) {
		t.Fatalf("erro = %v, esperado errWeightChangeLocked", err)
	}

	if w := loadWeight(t, user.ID); w != 79 {
		t.Errorf("peso = %v, esperado 79 (a alteração travada não pode gravar)", w)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 1 {
		t.Errorf("registros = %d, esperado 1", n)
	}
}

// Com a trava ativa, salvar o perfil sem mexer no peso continua funcionando.
func TestApplyUserUpdateLockOnlyBlocksWeight(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryPatientUpdate, now.Add(-24*time.Hour))

	request := updateRequest(user, 80)
	request.Height = 171

	updated, err := applyUserUpdate(user.ID, request, now)
	if err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}
	if updated.Height != 171 {
		t.Errorf("altura = %d, esperado 171", updated.Height)
	}
}

func TestApplyUserUpdateAllowsChangeAfterAWeek(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryPatientUpdate, now.Add(-8*24*time.Hour))

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 79), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 2 {
		t.Errorf("registros = %d, esperado 2", n)
	}
}

// O peso do cadastro não trava: quem acabou de criar a conta pode corrigir um
// peso digitado errado.
func TestApplyUserUpdateInitialWeightDoesNotLock(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryInitial, now)

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 78), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}
}

func TestApplyUserUpdateRoundsWeightToOneDecimal(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 83.46), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}
	if w := loadWeight(t, user.ID); w != 83.5 {
		t.Errorf("peso = %v, esperado 83.5", w)
	}

	// 83.54 arredonda para o mesmo 83.5: não é alteração, então nem trava.
	if _, err := applyUserUpdate(user.ID, updateRequest(user, 83.54), now); err != nil {
		t.Fatalf("mesmo peso arredondado não deveria travar: %v", err)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 1 {
		t.Errorf("registros = %d, esperado 1", n)
	}
}

func TestListWeightHistoryIsChronological(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 78)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryInitial, now.Add(-20*24*time.Hour))
	insertWeightEntry(t, user.ID, 78, schemas.WeightEntryPatientUpdate, now.Add(-2*24*time.Hour))
	insertWeightEntry(t, user.ID, 79, schemas.WeightEntryPatientUpdate, now.Add(-10*24*time.Hour))

	history, err := listWeightHistory(user.ID, now)
	if err != nil {
		t.Fatalf("listWeightHistory: %v", err)
	}

	if len(history.Entries) != 3 {
		t.Fatalf("registros = %d, esperado 3", len(history.Entries))
	}
	got := []float64{history.Entries[0].Weight, history.Entries[1].Weight, history.Entries[2].Weight}
	if got[0] != 80 || got[1] != 79 || got[2] != 78 {
		t.Errorf("ordem = %v, esperado [80 79 78]", got)
	}
	if history.NextChangeAt == nil {
		t.Error("alteração de 2 dias atrás deveria travar até completar 7 dias")
	}
}
