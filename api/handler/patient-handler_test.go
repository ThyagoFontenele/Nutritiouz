package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
)

// Testes do cadastro de paciente feito pelo nutricionista. Reaproveitam o
// TestMain e o requireDB de ai-feedback-handler_test.go — o pacote é o mesmo.
//
// O que importa aqui é o efeito conjunto: a conta e o vínculo saem da mesma
// transação, e o e-mail continua único no sistema.

// newNutritionist cria um nutricionista descartável e agenda sua remoção. O
// que pendurar nele (vínculos, convites) sai por ON DELETE CASCADE.
func newNutritionist(t *testing.T, label string) schemas.Nutritionist {
	t.Helper()

	unique := time.Now().UnixNano()

	nutritionist := schemas.Nutritionist{
		Name:      "Nutri " + label,
		Email:     fmt.Sprintf("nutri-%s-%d@test.local", label, unique),
		Password:  "x",
		Phone:     "0",
		CRN:       fmt.Sprintf("P%d", unique%1_000_000_000),
		CreatedAt: time.Now().UTC(),
	}

	if err := db.Table(tables.Nutritionist).Create(&nutritionist).Error; err != nil {
		t.Fatalf("criando nutricionista: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.Nutritionist).Where("id = ?", nutritionist.ID).Delete(&schemas.Nutritionist{})
	})

	return nutritionist
}

// newPatientRequest devolve um payload válido de cadastro. Só o e-mail varia
// entre os testes, então é o único parâmetro.
func newPatientRequest(email string) validators.SaveUserRequest {
	return validators.SaveUserRequest{
		Name:           "Paciente Teste",
		Email:          email,
		Password:       "123456",
		Height:         165,
		Weight:         60,
		Gender:         schemas.Female,
		CaloriesBurned: 2000,
		ActivityLevel:  schemas.ModerateActivity,
		DietType:       schemas.Traditional,
		Goal:           schemas.MaintainWeight,
		BirthDate:      "1995-01-20T00:00:00Z",
	}
}

// callCreatePatient roda o handler como se a rota tivesse passado pelo
// RequireNutritionistAuth, que é quem põe o nutricionista no contexto.
func callCreatePatient(t *testing.T, nutritionist schemas.Nutritionist, request validators.SaveUserRequest) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("serializando payload: %v", err)
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/nutritionist/patients", bytes.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Set("nutritionist", nutritionist.ToResponse())

	// A conta sobrevive ao nutricionista (é ela que o paciente usa para entrar),
	// então o cascade não a leva junto e a limpeza é explícita.
	t.Cleanup(func() {
		db.Table(tables.User).Where("email = ?", request.Email).Delete(&schemas.User{})
	})

	CreatePatientHandler(ctx)

	return recorder
}

func TestCreatePatientLinksAccountToNutritionist(t *testing.T) {
	requireDB(t)
	gin.SetMode(gin.TestMode)

	nutritionist := newNutritionist(t, "cadastro")
	request := newPatientRequest(fmt.Sprintf("paciente-%d@test.local", time.Now().UnixNano()))

	recorder := callCreatePatient(t, nutritionist, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200. corpo: %s", recorder.Code, recorder.Body.String())
	}

	var response schemas.UserResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("lendo resposta: %v", err)
	}
	if response.ID == 0 {
		t.Fatal("resposta sem id de usuário")
	}

	var link schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, response.ID).
		First(&link).Error; err != nil {
		t.Fatalf("vínculo não criado: %v", err)
	}

	// A senha vai hasheada e nunca volta na resposta.
	var stored schemas.User
	if err := db.Table(tables.User).First(&stored, response.ID).Error; err != nil {
		t.Fatalf("usuário não criado: %v", err)
	}
	if stored.Password == request.Password || stored.Password == "" {
		t.Error("senha gravada sem hash")
	}

	// O peso do cadastro abre o histórico, como peso inicial.
	var entries []schemas.UserWeightHistory
	if err := db.Table(tables.UserWeightHistory).Where("user_id = ?", response.ID).Find(&entries).Error; err != nil {
		t.Fatalf("lendo histórico de peso: %v", err)
	}
	if len(entries) != 1 || entries[0].Source != schemas.WeightEntryInitial || entries[0].Weight != request.Weight {
		t.Errorf("histórico = %+v, esperado um peso inicial de %v", entries, request.Weight)
	}
}

func TestCreatePatientRejectsEmailAlreadyRegistered(t *testing.T) {
	requireDB(t)
	gin.SetMode(gin.TestMode)

	nutritionist := newNutritionist(t, "duplicado")
	email := fmt.Sprintf("duplicado-%d@test.local", time.Now().UnixNano())

	if recorder := callCreatePatient(t, nutritionist, newPatientRequest(email)); recorder.Code != http.StatusOK {
		t.Fatalf("primeiro cadastro falhou: %s", recorder.Body.String())
	}

	recorder := callCreatePatient(t, nutritionist, newPatientRequest(email))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperado 400", recorder.Code)
	}

	var patients int64
	db.Table(tables.NutritionistPatient).Where("nutritionist_id = ?", nutritionist.ID).Count(&patients)
	if patients != 1 {
		t.Errorf("vínculos = %d, esperado 1", patients)
	}
}

// Um e-mail sem conta pode ter convite pendente de uma conta anterior excluída.
// Depois do cadastro esse convite não pode mais ser aceito, então o handler o
// recusa junto — senão ele ficaria morto na fila do paciente.
func TestCreatePatientRejectsPendingInvitesForTheEmail(t *testing.T) {
	requireDB(t)
	gin.SetMode(gin.TestMode)

	nutritionist := newNutritionist(t, "convite")
	other := newNutritionist(t, "outro")
	email := fmt.Sprintf("convidado-%d@test.local", time.Now().UnixNano())

	invite := schemas.PatientInvite{
		NutritionistID: other.ID,
		UserEmail:      email,
		Status:         schemas.InvitePending,
		CreatedAt:      time.Now().UTC(),
	}
	if err := db.Table(tables.PatientInvite).Create(&invite).Error; err != nil {
		t.Fatalf("criando convite: %v", err)
	}

	if recorder := callCreatePatient(t, nutritionist, newPatientRequest(email)); recorder.Code != http.StatusOK {
		t.Fatalf("cadastro falhou: %s", recorder.Body.String())
	}

	var stored schemas.PatientInvite
	if err := db.Table(tables.PatientInvite).First(&stored, invite.ID).Error; err != nil {
		t.Fatalf("lendo convite: %v", err)
	}
	if stored.Status != schemas.InviteRejected {
		t.Errorf("status do convite = %d, esperado %d (recusado)", stored.Status, schemas.InviteRejected)
	}
}
