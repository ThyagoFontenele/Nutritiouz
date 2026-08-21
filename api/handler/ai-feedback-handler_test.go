package handler

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/config"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/joho/godotenv"
)

// Estes testes rodam contra o MySQL de desenvolvimento, o mesmo que o
// docker-compose sobe. Não há banco em memória: os handlers usam o *gorm.DB de
// pacote e as regras que importam aqui (unicidade, exclusividade, leitura em
// lote) são justamente as que só o banco garante de verdade.
//
//	docker-compose up -d     # na raiz do repo
//	cd api && go test ./...
//
// Sem banco disponível os testes são marcados como SKIP, nunca como PASS.

var dbReady bool

func TestMain(m *testing.M) {
	// godotenv procura no diretório de trabalho, que em teste é o do pacote.
	_ = godotenv.Load("../.env")

	// Mesma ordem do main.go: config.InitializeDB loga antes de conectar e usa o
	// logger de pacote, que só existe depois desta chamada.
	config.GetLogger("test")

	if err := config.Init(); err == nil {
		InitializeHandler()
		// sql.Open é preguiçoso, então só um round-trip real prova conexão.
		if err := db.Exec("SELECT 1").Error; err == nil {
			dbReady = true
		} else {
			fmt.Fprintf(os.Stderr, "MySQL inacessível: %v\n", err)
		}
	} else {
		fmt.Fprintf(os.Stderr, "config.Init falhou: %v\n", err)
	}

	os.Exit(m.Run())
}

func requireDB(t *testing.T) {
	t.Helper()
	if !dbReady {
		t.Skip("MySQL indisponível — rode `docker-compose up -d` na raiz do repositório")
	}
}

func ratingPtr(r schemas.AiFeedbackRating) *schemas.AiFeedbackRating {
	return &r
}

// fixture é um paciente vinculado a um nutricionista, com interações de IA
// prontas para receber feedback.
type fixture struct {
	nutritionistID uint
	patientID      uint
	historyIDs     []uint
}

// newFixture cria dados próprios em vez de reaproveitar o seed, para os testes
// não dependerem dele nem o corromperem. O cleanup apaga o usuário e o
// nutricionista, e todo o resto sai por ON DELETE CASCADE.
func newFixture(t *testing.T, interactions int) fixture {
	t.Helper()

	unique := time.Now().UnixNano()
	now := time.Now().UTC()

	nutritionist := schemas.Nutritionist{
		Name:     "Nutri Teste",
		Email:    fmt.Sprintf("nutri-%d@test.local", unique),
		Password: "x",
		Phone:    "0",
		// crn é nvarchar(20), então o sufixo entra reduzido.
		CRN:       fmt.Sprintf("C%d", unique%1_000_000_000),
		CreatedAt: now,
	}
	if err := db.Table(tables.Nutritionist).Create(&nutritionist).Error; err != nil {
		t.Fatalf("criando nutricionista: %v", err)
	}

	// Cada limpeza é registrada assim que o registro existe, e não no fim da
	// função: se um insert seguinte falhar, o que já foi criado ainda sai.
	t.Cleanup(func() {
		db.Table(tables.Nutritionist).Where("id = ?", nutritionist.ID).Delete(&schemas.Nutritionist{})
	})

	user := schemas.User{
		Name:     "Paciente Teste",
		Email:    fmt.Sprintf("paciente-%d@test.local", unique),
		Password: "x",
		// birth_date é NOT NULL e o MySQL recusa o zero value de time.Time
		// ('0000-00-00'), então precisa de uma data real.
		BirthDate: time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt: now,
	}
	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		t.Fatalf("criando paciente: %v", err)
	}

	// LIFO: o paciente sai antes do nutricionista. O vínculo, as interações e o
	// feedback vão embora por ON DELETE CASCADE.
	t.Cleanup(func() {
		db.Table(tables.User).Where("id = ?", user.ID).Delete(&schemas.User{})
	})

	link := schemas.NutritionistPatient{
		NutritionistID: nutritionist.ID,
		UserID:         user.ID,
		CreatedAt:      now,
	}
	if err := db.Table(tables.NutritionistPatient).Create(&link).Error; err != nil {
		t.Fatalf("vinculando paciente: %v", err)
	}

	historyIDs := make([]uint, 0, interactions)
	for i := 0; i < interactions; i++ {
		row := schemas.UserAiHistory{
			UserID: user.ID,
			Type:   schemas.AIHistoryFoodSuggestion,
			Input:  `{"foods":["a","b"]}`,
			Output: `{"suggestion":{"name":"a","calories":10},"explanation":"pois é"}`,
			// Ordem crescente garantida: quanto maior o i, mais recente.
			CreatedAt: now.Add(time.Duration(i) * time.Minute),
		}
		if err := db.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
			t.Fatalf("criando interação de IA: %v", err)
		}
		historyIDs = append(historyIDs, row.ID)
	}

	return fixture{nutritionistID: nutritionist.ID, patientID: user.ID, historyIDs: historyIDs}
}

func (f fixture) countFeedback(t *testing.T, historyID uint) int64 {
	t.Helper()

	var count int64
	err := db.Table(tables.AiHistoryFeedback).
		Where("ai_history_id = ?", historyID).
		Count(&count).Error
	if err != nil {
		t.Fatalf("contando feedback: %v", err)
	}

	return count
}

func (f fixture) loadFeedback(t *testing.T, historyID uint) schemas.AiHistoryFeedback {
	t.Helper()

	var row schemas.AiHistoryFeedback
	err := db.Table(tables.AiHistoryFeedback).
		Where("ai_history_id = ? AND nutritionist_id = ?", historyID, f.nutritionistID).
		First(&row).Error
	if err != nil {
		t.Fatalf("carregando feedback: %v", err)
	}

	return row
}

// Like e dislike são mutuamente exclusivos e a troca é uma ação só (CA-02).
func TestUpsertAiFeedbackRatingIsExclusive(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]
	now := time.Now().UTC()

	if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "", now); err != nil {
		t.Fatalf("salvando like: %v", err)
	}

	saved, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackDislike), "", now)
	if err != nil {
		t.Fatalf("trocando para dislike: %v", err)
	}

	if saved.Rating == nil || *saved.Rating != schemas.AiFeedbackDislike {
		t.Errorf("rating = %v, esperado dislike", saved.Rating)
	}
	if got := f.countFeedback(t, history); got != 1 {
		t.Errorf("linhas de feedback = %d, esperado 1", got)
	}
}

// Tocar na avaliação ativa remove o feedback, e sem comentário ele deixa de
// existir por completo (CA-03 e decisão 8.1.5).
func TestUpsertAiFeedbackTogglesOffToNothing(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]
	now := time.Now().UTC()

	if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "", now); err != nil {
		t.Fatalf("salvando like: %v", err)
	}

	saved, err := upsertAiFeedback(f.nutritionistID, history, nil, "", now)
	if err != nil {
		t.Fatalf("removendo avaliação: %v", err)
	}

	if saved != nil {
		t.Errorf("esperado nenhum feedback, veio %+v", saved)
	}
	if got := f.countFeedback(t, history); got != 0 {
		t.Errorf("linhas de feedback = %d, esperado 0", got)
	}
}

// Um comentário sozinho é feedback válido, sem nenhuma avaliação (CA-04).
func TestUpsertAiFeedbackAcceptsCommentWithoutRating(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]

	saved, err := upsertAiFeedback(f.nutritionistID, history, nil, "cuidado com a porção", time.Now().UTC())
	if err != nil {
		t.Fatalf("salvando comentário: %v", err)
	}

	if saved == nil {
		t.Fatal("esperado feedback salvo, veio nil")
	}
	if saved.Rating != nil {
		t.Errorf("rating = %v, esperado nil", *saved.Rating)
	}
	if saved.Comment != "cuidado com a porção" {
		t.Errorf("comment = %q", saved.Comment)
	}
}

// Nenhuma sequência de ações produz dois feedbacks do mesmo nutricionista para a
// mesma interação (CA-08). O índice único é o que garante isso: o teste força a
// corrida inserindo direto, por baixo do upsert.
func TestUpsertAiFeedbackIsUniquePerNutritionistAndInteraction(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]
	now := time.Now().UTC()

	for i := 0; i < 5; i++ {
		if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "de novo", now); err != nil {
			t.Fatalf("upsert %d: %v", i, err)
		}
	}

	if got := f.countFeedback(t, history); got != 1 {
		t.Fatalf("linhas de feedback = %d, esperado 1", got)
	}

	duplicate := schemas.AiHistoryFeedback{
		AiHistoryID:    history,
		NutritionistID: f.nutritionistID,
		Rating:         ratingPtr(schemas.AiFeedbackDislike),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := db.Table(tables.AiHistoryFeedback).Create(&duplicate).Error; err == nil {
		t.Error("insert duplicado passou; o índice unique_feedback_per_interaction não está valendo")
	}
}

// Editar um feedback já lido devolve ele para não lido, para o badge do paciente
// reaparecer (decisão 8.1.3).
func TestUpsertAiFeedbackResetsReadState(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]
	now := time.Now().UTC()

	if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "primeira versão", now); err != nil {
		t.Fatalf("salvando feedback: %v", err)
	}
	if err := markPatientFeedbackRead(f.patientID, now); err != nil {
		t.Fatalf("marcando como lido: %v", err)
	}
	if got := f.loadFeedback(t, history); got.ReadAt == nil {
		t.Fatal("read_at deveria estar preenchido depois da leitura")
	}

	if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "corrigindo o que eu disse", now); err != nil {
		t.Fatalf("editando feedback: %v", err)
	}

	if got := f.loadFeedback(t, history); got.ReadAt != nil {
		t.Errorf("read_at = %v, esperado nil depois da edição", got.ReadAt)
	}
}

// Abrir a tela marca todos os pendentes de uma vez — o paciente não precisa
// rolar até o fim nem abrir item por item (CA-13).
func TestMarkPatientFeedbackReadInBatch(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 3)
	now := time.Now().UTC()

	for _, history := range f.historyIDs {
		if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "", now); err != nil {
			t.Fatalf("salvando feedback: %v", err)
		}
	}

	unread, err := countPatientUnreadFeedback(f.patientID)
	if err != nil {
		t.Fatalf("contando não lidos: %v", err)
	}
	if unread != 3 {
		t.Fatalf("não lidos = %d, esperado 3", unread)
	}

	if err := markPatientFeedbackRead(f.patientID, now); err != nil {
		t.Fatalf("marcando em lote: %v", err)
	}

	unread, err = countPatientUnreadFeedback(f.patientID)
	if err != nil {
		t.Fatalf("contando não lidos: %v", err)
	}
	if unread != 0 {
		t.Errorf("não lidos = %d, esperado 0", unread)
	}
}

// A lista do paciente traz só interações com feedback, em ordem crescente
// (CA-15 e CA-16).
func TestListPatientFeedbackEntriesOnlyWithFeedbackAscending(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 3)
	now := time.Now().UTC()

	// Feedback na primeira e na terceira; a do meio fica de fora.
	for _, i := range []int{0, 2} {
		if _, err := upsertAiFeedback(f.nutritionistID, f.historyIDs[i], ratingPtr(schemas.AiFeedbackLike), "", now); err != nil {
			t.Fatalf("salvando feedback: %v", err)
		}
	}

	entries, err := listPatientFeedbackEntries(f.patientID)
	if err != nil {
		t.Fatalf("listando: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("entradas = %d, esperado 2 (a interação sem feedback não deve aparecer)", len(entries))
	}
	if entries[0].ID != f.historyIDs[0] || entries[1].ID != f.historyIDs[2] {
		t.Errorf("ordem = [%d %d], esperado [%d %d]",
			entries[0].ID, entries[1].ID, f.historyIDs[0], f.historyIDs[2])
	}
	for i, entry := range entries {
		if entry.Feedback == nil {
			t.Errorf("entrada %d veio sem feedback", i)
		}
		if !entry.Unread {
			t.Errorf("entrada %d deveria estar não lida", i)
		}
	}
}

// Desvincular o paciente apaga o feedback daquele par: é conteúdo que o paciente
// vê na própria tela, não prontuário.
func TestUnlinkPatientRemovesFeedback(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 1)
	history := f.historyIDs[0]

	if _, err := upsertAiFeedback(f.nutritionistID, history, ratingPtr(schemas.AiFeedbackLike), "até logo", time.Now().UTC()); err != nil {
		t.Fatalf("salvando feedback: %v", err)
	}

	if err := unlinkPatient(f.nutritionistID, f.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}

	if got := f.countFeedback(t, history); got != 0 {
		t.Errorf("linhas de feedback = %d, esperado 0 depois do desvínculo", got)
	}
}
