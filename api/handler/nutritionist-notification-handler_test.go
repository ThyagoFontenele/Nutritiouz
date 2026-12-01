package handler

import (
	"testing"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/chat"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

func mustNotifications(t *testing.T, nutritionistID, patientID uint) map[uint]*PatientNotifications {
	t.Helper()

	result, err := loadPatientNotifications(nutritionistID, patientID)
	if err != nil {
		t.Fatalf("carregando notificações: %v", err)
	}

	return result
}

// Conta só o que veio do paciente e ainda é novo; o que o nutricionista
// escreveu ou já viu não vira badge.
func TestPatientNotificationsCountChatAndNewAiHistory(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 2)
	now := time.Now().UTC()

	mustSend(t, f.pair(), schemas.ChatSenderPatient, "oi", now)
	mustSend(t, f.pair(), schemas.ChatSenderNutritionist, "olá", now)

	got := mustNotifications(t, f.nutritionistID, 0)[f.patientID]
	if got == nil {
		t.Fatal("paciente com novidades não apareceu")
	}
	if got.UnreadChat != 1 {
		t.Errorf("UnreadChat = %d, esperado 1 (só a mensagem do paciente)", got.UnreadChat)
	}
	// Nunca abriu a aba: todo o histórico conta como novo.
	if got.NewAiHistory != 2 {
		t.Errorf("NewAiHistory = %d, esperado 2", got.NewAiHistory)
	}

	// As interações da fixture ficam alguns minutos no futuro.
	if err := markAiHistorySeen(f.nutritionistID, f.patientID, now.Add(time.Hour)); err != nil {
		t.Fatalf("marcando visto: %v", err)
	}
	if err := markChatRead(f.pair(), schemas.ChatSenderNutritionist, now); err != nil {
		t.Fatalf("marcando lido: %v", err)
	}

	if got := mustNotifications(t, f.nutritionistID, 0); got[f.patientID] != nil {
		t.Errorf("depois de ver tudo ainda há novidades: %+v", *got[f.patientID])
	}

	// Interação posterior ao visto volta a contar; tipo que a aba não mostra, não.
	for _, kind := range []schemas.AIHistoryType{schemas.AIHistoryFoodReplace, schemas.AIHistoryType(99)} {
		row := schemas.UserAiHistory{UserID: f.patientID, Type: kind, Input: "{}", Output: "{}", CreatedAt: now.Add(2 * time.Hour)}
		if err := db.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
			t.Fatalf("criando interação: %v", err)
		}
	}

	got = mustNotifications(t, f.nutritionistID, f.patientID)[f.patientID]
	if got == nil || got.NewAiHistory != 1 || got.UnreadChat != 0 {
		t.Errorf("depois de nova interação: %+v, esperado só 1 de IA", got)
	}
}

// Um nutricionista não vê badge de paciente alheio, e ex-paciente some da conta
// mesmo com mensagens não lidas no banco.
func TestPatientNotificationsAreScopedToActiveLinks(t *testing.T) {
	requireDB(t)
	a := newFixture(t, 1)
	b := newFixture(t, 0)

	mustSend(t, a.pair(), schemas.ChatSenderPatient, "só para a nutri A", time.Now().UTC())

	if got := mustNotifications(t, b.nutritionistID, 0); len(got) != 0 {
		t.Errorf("nutricionista B vê novidades de outro paciente: %d", len(got))
	}
	if got := mustNotifications(t, b.nutritionistID, a.patientID); len(got) != 0 {
		t.Errorf("filtro por paciente vazou paciente alheio: %d", len(got))
	}

	if err := unlinkPatient(a.nutritionistID, a.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}
	if got := mustNotifications(t, a.nutritionistID, 0); len(got) != 0 {
		t.Errorf("ex-paciente continua com badge: %d", len(got))
	}
}

// Usar a IA avisa o canal do nutricionista do paciente.
func TestSaveAIHistoryNotifiesNutritionistInbox(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	events, unsubscribe := chatHub.Subscribe(chat.InboxKey(f.nutritionistID))
	defer unsubscribe()

	saveAIHistory(f.patientID, schemas.AIHistoryFoodSuggestion,
		map[string]any{"foods": []string{"a"}}, map[string]any{}, map[string]any{"explanation": "x"}, schemas.AiCallMetrics{})

	select {
	case <-events:
	case <-time.After(time.Second):
		t.Fatal("o canal do nutricionista não recebeu o aviso")
	}
}
