package handler

import (
	"fmt"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
)

// Testes do histórico de peso, que guarda no máximo um registro por dia.
// Reaproveitam o TestMain e o requireDB de ai-feedback-handler_test.go. Rodam
// contra o banco porque a regra depende do histórico gravado e da transação de
// applyUserUpdate e applyWeightUpdate.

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

func loadEntries(t *testing.T, userID uint) []schemas.UserWeightHistory {
	t.Helper()

	var entries []schemas.UserWeightHistory
	if err := db.Table(tables.UserWeightHistory).
		Where("user_id = ?", userID).
		Order("created_at, id").
		Find(&entries).Error; err != nil {
		t.Fatalf("lendo histórico: %v", err)
	}
	return entries
}

func TestDayBoundsFollowsBrasiliaMidnight(t *testing.T) {
	// 02:30 UTC ainda é 23:30 do dia anterior em Brasília.
	now := time.Date(2026, time.October, 11, 2, 30, 0, 0, time.UTC)

	start, end := dayBounds(now)

	if want := time.Date(2026, time.October, 10, 3, 0, 0, 0, time.UTC); !start.Equal(want) {
		t.Errorf("início = %v, esperado %v", start, want)
	}
	if want := time.Date(2026, time.October, 11, 3, 0, 0, 0, time.UTC); !end.Equal(want) {
		t.Errorf("fim = %v, esperado %v", end, want)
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
	if n := len(loadEntries(t, user.ID)); n != 0 {
		t.Errorf("registros = %d, esperado 0 para o mesmo peso", n)
	}
}

func TestApplyUserUpdateRecordsChange(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 79.5), time.Now().UTC()); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}

	if w := loadWeight(t, user.ID); w != 79.5 {
		t.Errorf("peso = %v, esperado 79.5", w)
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 1 {
		t.Errorf("registros = %d, esperado 1", n)
	}
}

// Várias alterações no mesmo dia viram um registro só, com o último peso.
func TestApplyUserUpdateKeepsOneEntryPerDay(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()

	for i, weight := range []float64{79, 78.5, 78} {
		if _, err := applyUserUpdate(user.ID, updateRequest(user, weight), now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("alteração %d: %v", i+1, err)
		}
	}

	entries := loadEntries(t, user.ID)
	if len(entries) != 1 {
		t.Fatalf("registros = %d, esperado 1", len(entries))
	}
	if entries[0].Weight != 78 {
		t.Errorf("peso do registro = %v, esperado o último (78)", entries[0].Weight)
	}
	if w := loadWeight(t, user.ID); w != 78 {
		t.Errorf("peso do perfil = %v, esperado 78", w)
	}
}

func TestApplyUserUpdateNewDayCreatesNewEntry(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryPatientUpdate, now.Add(-24*time.Hour))

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 79), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}

	entries := loadEntries(t, user.ID)
	if len(entries) != 2 {
		t.Fatalf("registros = %d, esperado 2", len(entries))
	}
	if entries[0].Weight != 80 || entries[1].Weight != 79 {
		t.Errorf("pesos = [%v %v], esperado [80 79]", entries[0].Weight, entries[1].Weight)
	}
}

// Corrigir no mesmo dia o peso do cadastro atualiza o peso inicial em vez de
// criar um segundo ponto no gráfico.
func TestApplyUserUpdateSameDayAsSignupUpdatesInitialEntry(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryInitial, now)

	if _, err := applyUserUpdate(user.ID, updateRequest(user, 78), now); err != nil {
		t.Fatalf("applyUserUpdate: %v", err)
	}

	entries := loadEntries(t, user.ID)
	if len(entries) != 1 {
		t.Fatalf("registros = %d, esperado 1", len(entries))
	}
	if entries[0].Source != schemas.WeightEntryInitial || entries[0].Weight != 78 {
		t.Errorf("registro = %+v, esperado peso inicial corrigido para 78", entries[0])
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
	if entries := loadEntries(t, user.ID); len(entries) != 1 || entries[0].Weight != 83.5 {
		t.Errorf("histórico = %+v, esperado um registro de 83.5", entries)
	}
}

func TestApplyWeightUpdateChangesOnlyWeightAndGoal(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)

	updated, err := applyWeightUpdate(user.ID, validators.UpdateWeightRequest{Weight: 78.2, CaloriesBurned: 1900}, time.Now().UTC())
	if err != nil {
		t.Fatalf("applyWeightUpdate: %v", err)
	}

	if updated.Weight != 78.2 || updated.CaloriesBurned != 1900 {
		t.Errorf("peso/meta = %v/%d, esperado 78.2/1900", updated.Weight, updated.CaloriesBurned)
	}
	if updated.Name != user.Name || updated.Height != user.Height {
		t.Error("o resto do perfil não deveria mudar")
	}
	if n := countWeightEntries(t, user.ID, schemas.WeightEntryPatientUpdate); n != 1 {
		t.Errorf("registros = %d, esperado 1", n)
	}
}

// Sem meta no corpo, a meta atual é mantida.
func TestApplyWeightUpdateKeepsGoalWhenNotSent(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 80)

	updated, err := applyWeightUpdate(user.ID, validators.UpdateWeightRequest{Weight: 79}, time.Now().UTC())
	if err != nil {
		t.Fatalf("applyWeightUpdate: %v", err)
	}
	if updated.CaloriesBurned != user.CaloriesBurned {
		t.Errorf("meta = %d, esperado manter %d", updated.CaloriesBurned, user.CaloriesBurned)
	}
}

func TestListWeightHistoryIsChronological(t *testing.T) {
	requireDB(t)

	user := newWeightUser(t, 78)
	now := time.Now().UTC()
	insertWeightEntry(t, user.ID, 80, schemas.WeightEntryInitial, now.Add(-20*24*time.Hour))
	insertWeightEntry(t, user.ID, 78, schemas.WeightEntryPatientUpdate, now.Add(-2*24*time.Hour))
	insertWeightEntry(t, user.ID, 79, schemas.WeightEntryPatientUpdate, now.Add(-10*24*time.Hour))

	history, err := listWeightHistory(user.ID)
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
}
