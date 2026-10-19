package handler

import (
	"bufio"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/chat"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (f fixture) pair() chat.PairKey {
	return chat.PairKey{NutritionistID: f.nutritionistID, PatientID: f.patientID}
}

func (f fixture) countMessages(t *testing.T) int64 {
	t.Helper()

	var count int64
	if err := pairScope(db, f.pair()).Count(&count).Error; err != nil {
		t.Fatalf("contando mensagens: %v", err)
	}

	return count
}

func mustSend(t *testing.T, key chat.PairKey, sender schemas.ChatSender, text string, at time.Time) schemas.ChatMessage {
	t.Helper()

	message, err := createChatMessage(key, sender, text, at)
	if err != nil {
		t.Fatalf("enviando mensagem: %v", err)
	}

	return message
}

func mustUnread(t *testing.T, key chat.PairKey, viewer schemas.ChatSender) int {
	t.Helper()

	unread, err := countChatUnread(key, viewer)
	if err != nil {
		t.Fatalf("contando não lidas: %v", err)
	}

	return unread
}

func TestNormalizeChatText(t *testing.T) {
	if _, err := normalizeChatText("  \n\t "); !errors.Is(err, errChatTextEmpty) {
		t.Errorf("só espaços: err = %v, esperado errChatTextEmpty", err)
	}

	text, err := normalizeChatText("  oi, doutora  ")
	if err != nil || text != "oi, doutora" {
		t.Errorf("texto = %q, err = %v; esperado sem espaços nas pontas", text, err)
	}

	// O limite é em runas: 2000 emojis cabem, 2001 não.
	if _, err := normalizeChatText(strings.Repeat("🥦", schemas.ChatMessageMaxLength)); err != nil {
		t.Errorf("2000 runas: err = %v, esperado nil", err)
	}
	if _, err := normalizeChatText(strings.Repeat("🥦", schemas.ChatMessageMaxLength+1)); !errors.Is(err, errChatTextTooLong) {
		t.Errorf("2001 runas: err = %v, esperado errChatTextTooLong", err)
	}
}

// A timeline junta mensagens e feedback em ordem cronológica; o feedback conta
// pela data da última edição.
func TestListChatTimelineMergesFeedbackAndMessages(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	base := time.Now().UTC().Add(-time.Hour)

	mustSend(t, f.pair(), schemas.ChatSenderPatient, "primeira", base)
	if _, err := upsertAiFeedback(f.nutritionistID, f.historyIDs[0], ratingPtr(schemas.AiFeedbackLike), "boa", base.Add(time.Minute)); err != nil {
		t.Fatalf("salvando feedback: %v", err)
	}
	mustSend(t, f.pair(), schemas.ChatSenderNutritionist, "segunda", base.Add(2*time.Minute))

	items, err := listChatTimeline(f.pair(), schemas.ChatSenderPatient)
	if err != nil {
		t.Fatalf("listando: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("itens = %d, esperado 3", len(items))
	}
	wantKinds := []string{chatKindMessage, chatKindFeedback, chatKindMessage}
	for i, kind := range wantKinds {
		if items[i].Kind != kind {
			t.Errorf("item %d: kind = %q, esperado %q", i, items[i].Kind, kind)
		}
	}
	if items[0].Text != "primeira" || items[2].Text != "segunda" {
		t.Errorf("textos fora de ordem: %q, %q", items[0].Text, items[2].Text)
	}

	feedback := items[1]
	if feedback.Entry == nil || feedback.Entry.Feedback == nil || feedback.Entry.Feedback.Comment != "boa" {
		t.Fatalf("feedback sem a entrada da IA: %+v", feedback)
	}
	if feedback.Sender != schemas.ChatSenderNutritionist {
		t.Errorf("feedback deveria vir do nutricionista, veio de %d", feedback.Sender)
	}
	if !feedback.Unread || feedback.Entry.Unread {
		t.Errorf("não lido deve ir no item e não na entrada: item=%v entrada=%v", feedback.Unread, feedback.Entry.Unread)
	}

	// Para o nutricionista o feedback nunca aparece como não lido, nem a própria mensagem.
	nutriItems, err := listChatTimeline(f.pair(), schemas.ChatSenderNutritionist)
	if err != nil {
		t.Fatalf("listando como nutricionista: %v", err)
	}
	if nutriItems[1].Unread || nutriItems[2].Unread {
		t.Error("o nutricionista não pode ver o próprio conteúdo como não lido")
	}
	if !nutriItems[0].Unread {
		t.Error("a mensagem do paciente devia estar não lida para o nutricionista")
	}
}

// Uma conversa não vaza para outro par, nem de outro nutricionista nem de outro paciente.
func TestChatIsScopedToPair(t *testing.T) {
	requireDB(t)
	a := newFixture(t, 0)
	b := newFixture(t, 0)
	now := time.Now().UTC()

	mustSend(t, a.pair(), schemas.ChatSenderPatient, "só para a nutri A", now)

	items, err := listChatTimeline(b.pair(), schemas.ChatSenderNutritionist)
	if err != nil {
		t.Fatalf("listando: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("par B vê %d itens do par A", len(items))
	}

	cross := chat.PairKey{NutritionistID: b.nutritionistID, PatientID: a.patientID}
	if verifyPatientOwnership(cross.NutritionistID, cross.PatientID) {
		t.Fatal("nutricionista B não pode ser dona do paciente A")
	}
	if got := mustUnread(t, cross, schemas.ChatSenderNutritionist); got != 0 {
		t.Errorf("par cruzado tem %d não lidas", got)
	}
}

// O nutricionista de outro paciente recebe 404 na rota do chat, igual a um id inexistente.
func TestNutritionistChatRouteRejectsOtherPatient(t *testing.T) {
	requireDB(t)
	a := newFixture(t, 0)
	b := newFixture(t, 0)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/patients/:id/chat", func(ctx *gin.Context) {
		ctx.Set("nutritionist", schemas.NutritionistResponse{ID: b.nutritionistID})
	}, ListPatientChatHandler)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/patients/"+strconv.FormatUint(uint64(a.patientID), 10)+"/chat", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperado 404", recorder.Code)
	}
}

// Cada lado conta o que recebeu, e ler de um lado não mexe no outro.
func TestChatUnreadAndReadPerViewer(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	now := time.Now().UTC().Add(-time.Hour)

	mustSend(t, f.pair(), schemas.ChatSenderPatient, "oi", now)
	mustSend(t, f.pair(), schemas.ChatSenderNutritionist, "olá", now.Add(time.Minute))
	if _, err := upsertAiFeedback(f.nutritionistID, f.historyIDs[0], nil, "comentário", now.Add(2*time.Minute)); err != nil {
		t.Fatalf("salvando feedback: %v", err)
	}

	if got := mustUnread(t, f.pair(), schemas.ChatSenderNutritionist); got != 1 {
		t.Errorf("nutricionista: %d não lidas, esperado 1", got)
	}
	if got := mustUnread(t, f.pair(), schemas.ChatSenderPatient); got != 2 {
		t.Errorf("paciente: %d não lidas, esperado 2 (mensagem + feedback)", got)
	}

	if err := markChatRead(f.pair(), schemas.ChatSenderPatient, time.Now().UTC()); err != nil {
		t.Fatalf("marcando lido: %v", err)
	}
	if got := mustUnread(t, f.pair(), schemas.ChatSenderPatient); got != 0 {
		t.Errorf("paciente depois de ler: %d não lidas", got)
	}
	if got := mustUnread(t, f.pair(), schemas.ChatSenderNutritionist); got != 1 {
		t.Errorf("ler do lado do paciente mexeu no nutricionista: %d não lidas", got)
	}

	if err := markChatRead(f.pair(), schemas.ChatSenderNutritionist, time.Now().UTC()); err != nil {
		t.Fatalf("marcando lido: %v", err)
	}
	if got := mustUnread(t, f.pair(), schemas.ChatSenderNutritionist); got != 0 {
		t.Errorf("nutricionista depois de ler: %d não lidas", got)
	}
}

// Só quem escreveu edita ou exclui; para o outro lado a mensagem "não existe".
func TestChatMessageEditAndDeleteOnlyBySender(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	created := time.Now().UTC().Add(-time.Hour)

	message := mustSend(t, f.pair(), schemas.ChatSenderPatient, "original", created)

	if _, err := updateChatMessage(f.pair(), schemas.ChatSenderNutritionist, message.ID, "invasão", time.Now().UTC()); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("nutricionista editando mensagem do paciente: err = %v, esperado not found", err)
	}
	if err := deleteChatMessage(f.pair(), schemas.ChatSenderNutritionist, message.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("nutricionista excluindo mensagem do paciente: err = %v, esperado not found", err)
	}

	other := newFixture(t, 0)
	if _, err := updateChatMessage(other.pair(), schemas.ChatSenderPatient, message.ID, "outro par", time.Now().UTC()); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("outro par editando: err = %v, esperado not found", err)
	}

	updated, err := updateChatMessage(f.pair(), schemas.ChatSenderPatient, message.ID, "corrigida", created.Add(time.Minute))
	if err != nil {
		t.Fatalf("editando: %v", err)
	}
	if !chatItemFromMessage(updated, schemas.ChatSenderPatient).Edited {
		t.Error("mensagem editada devia sair marcada como editada")
	}

	items, err := listChatTimeline(f.pair(), schemas.ChatSenderPatient)
	if err != nil {
		t.Fatalf("listando: %v", err)
	}
	if len(items) != 1 || items[0].Text != "corrigida" || !items[0].Edited {
		t.Fatalf("timeline depois da edição: %+v", items)
	}

	if err := deleteChatMessage(f.pair(), schemas.ChatSenderPatient, message.ID); err != nil {
		t.Fatalf("excluindo: %v", err)
	}
	if got := f.countMessages(t); got != 0 {
		t.Errorf("mensagens depois da exclusão = %d", got)
	}
}

// As mensagens sobrevivem ao desvínculo (decisão de produto), ao contrário do feedback.
func TestUnlinkPatientKeepsChatMessages(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	mustSend(t, f.pair(), schemas.ChatSenderPatient, "até mais", time.Now().UTC())

	if err := unlinkPatient(f.nutritionistID, f.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}

	if got := f.countMessages(t); got != 1 {
		t.Errorf("mensagens depois do desvínculo = %d, esperado 1", got)
	}
	if verifyPatientOwnership(f.nutritionistID, f.patientID) {
		t.Error("o vínculo devia ter saído")
	}
}

// O stream SSE entrega o aviso publicado e sai do hub quando o cliente fecha.
func TestStreamChatDeliversChangesAndCleansUp(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	key := f.pair()

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/stream", func(ctx *gin.Context) {
		ctx.Set("user", schemas.UserResponse{ID: f.patientID})
	}, StreamMyChatHandler)

	server := httptest.NewServer(router)
	defer server.Close()

	response, err := http.Get(server.URL + "/stream")
	if err != nil {
		t.Fatalf("abrindo stream: %v", err)
	}

	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("Content-Type = %q", got)
	}

	waitFor(t, "a conexão entrar no hub", func() bool { return chatHub.Count(key) == 1 })

	chatHub.Publish(key)

	lines := make(chan string)
	go func() {
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
		close(lines)
	}()

	deadline := time.After(2 * time.Second)
	for got := false; !got; {
		select {
		case line, open := <-lines:
			if !open {
				t.Fatal("stream fechou antes do evento")
			}
			got = line == "event:changed"
		case <-deadline:
			t.Fatal("o evento changed não chegou")
		}
	}

	response.Body.Close()
	waitFor(t, "a conexão sair do hub", func() bool { return chatHub.Count(key) == 0 })
}

func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("tempo esgotado esperando %s", what)
}
