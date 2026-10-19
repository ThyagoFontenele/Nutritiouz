package handler

import (
	"net/http"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/chat"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
)

// Badges do nutricionista: o que há de novo em cada paciente.
//
// Duas fontes, contadas no banco a cada pedido:
//   - mensagens do paciente no chat ainda não lidas pelo nutricionista;
//   - interações do paciente com a IA (as que aparecem na aba Histórico de IA)
//     criadas depois da última vez que o nutricionista abriu a aba
//     (NutritionistPatient.ai_history_seen_at; NULL = nunca abriu).
//
// O tempo real usa o mesmo hub do chat, no canal chat.InboxKey do
// nutricionista: quando um paciente usa a IA ou escreve, a listagem e o detalhe
// abertos recarregam os contadores.

// PatientNotifications é o que há de novo em um paciente.
type PatientNotifications struct {
	PatientID    uint `json:"patientId"`
	UnreadChat   int  `json:"unreadChat"`
	NewAiHistory int  `json:"newAiHistory"`
}

// listedAiHistoryTypes são os tipos que a aba Histórico de IA mostra
// (mapAiHistoryRow): só eles podem virar badge, senão o nutricionista veria um
// número que a aba não explica.
var listedAiHistoryTypes = []schemas.AIHistoryType{
	schemas.AIHistoryFoodSuggestion,
	schemas.AIHistoryFoodReplace,
	schemas.AIHistoryFoodCalorieEquiv,
}

type patientCount struct {
	PatientID uint
	Total     int
}

// loadPatientNotifications conta o que há de novo nos pacientes vinculados ao
// nutricionista. patientID 0 traz todos; outro valor, só aquele paciente. Só
// pacientes com algo novo entram no mapa.
func loadPatientNotifications(nutritionistID, patientID uint) (map[uint]*PatientNotifications, error) {
	chatCounts := make([]patientCount, 0)
	chatQuery := db.Table(tables.ChatMessage+" cm").
		Select("cm.patient_id AS patient_id, COUNT(*) AS total").
		// O join com o vínculo deixa de fora conversas de ex-pacientes, que
		// continuam no banco depois do desvínculo.
		Joins("JOIN "+tables.NutritionistPatient+" np ON np.nutritionist_id = cm.nutritionist_id AND np.user_id = cm.patient_id").
		Where("cm.nutritionist_id = ? AND cm.sender = ? AND cm.read_at IS NULL", nutritionistID, schemas.ChatSenderPatient)
	if patientID != 0 {
		chatQuery = chatQuery.Where("cm.patient_id = ?", patientID)
	}
	if err := chatQuery.Group("cm.patient_id").Scan(&chatCounts).Error; err != nil {
		return nil, err
	}

	aiCounts := make([]patientCount, 0)
	aiQuery := db.Table(tables.NutritionistPatient+" np").
		Select("np.user_id AS patient_id, COUNT(*) AS total").
		Joins("JOIN "+tables.UserAiHistory+" uah ON uah.user_id = np.user_id").
		Where("np.nutritionist_id = ?", nutritionistID).
		Where("uah.type IN ?", listedAiHistoryTypes).
		Where("(np.ai_history_seen_at IS NULL OR uah.created_at > np.ai_history_seen_at)")
	if patientID != 0 {
		aiQuery = aiQuery.Where("np.user_id = ?", patientID)
	}
	if err := aiQuery.Group("np.user_id").Scan(&aiCounts).Error; err != nil {
		return nil, err
	}

	result := make(map[uint]*PatientNotifications)
	entry := func(id uint) *PatientNotifications {
		if existing, ok := result[id]; ok {
			return existing
		}
		created := &PatientNotifications{PatientID: id}
		result[id] = created
		return created
	}
	for _, count := range chatCounts {
		entry(count.PatientID).UnreadChat = count.Total
	}
	for _, count := range aiCounts {
		entry(count.PatientID).NewAiHistory = count.Total
	}

	return result, nil
}

// markAiHistorySeen registra que o nutricionista viu o histórico de IA do
// paciente até agora.
func markAiHistorySeen(nutritionistID, patientID uint, at time.Time) error {
	return db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionistID, patientID).
		Update("ai_history_seen_at", at).Error
}

// notifyPatientActivity avisa o nutricionista do paciente, se houver, de que
// algo mudou. Erro aqui não pode atrapalhar quem chamou: o badge se corrige na
// próxima carga.
func notifyPatientActivity(patientID uint) {
	link, linked, err := findUserNutritionist(patientID)
	if err != nil {
		logger.Errorf("error loading nutritionist link to notify (user=%d): %v", patientID, err.Error())
		return
	}
	if linked {
		chatHub.Publish(chat.InboxKey(link.NutritionistID))
	}
}

// ---------------------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------------------

// ListNutritionistNotificationsHandler devolve, para a listagem de pacientes,
// só os pacientes que têm algo novo.
func ListNutritionistNotificationsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	byPatient, err := loadPatientNotifications(nutritionist.ID, 0)
	if err != nil {
		logger.Errorf("error loading notifications (nutritionist=%d): %v", nutritionist.ID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading notifications")
		return
	}

	list := make([]PatientNotifications, 0, len(byPatient))
	for _, item := range byPatient {
		list = append(list, *item)
	}

	sendSuccess(ctx, list)
}

// GetPatientNotificationsHandler devolve os contadores de um paciente, para o
// botão de chat e a aba Histórico de IA do detalhe.
func GetPatientNotificationsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	byPatient, err := loadPatientNotifications(nutritionist.ID, patientID)
	if err != nil {
		logger.Errorf("error loading notifications (nutritionist=%d patient=%d): %v", nutritionist.ID, patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading notifications")
		return
	}

	response := PatientNotifications{PatientID: patientID}
	if item, found := byPatient[patientID]; found {
		response = *item
	}

	sendSuccess(ctx, response)
}

// MarkPatientAiHistorySeenHandler é chamado quando a aba Histórico de IA termina
// de carregar: o que ela mostrou deixa de ser novo.
func MarkPatientAiHistorySeenHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	if err := markAiHistorySeen(nutritionist.ID, patientID, services.GetCurrentTime()); err != nil {
		logger.Errorf("error marking ai history as seen (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error marking ai history as seen")
		return
	}

	// Outras abas do navegador do mesmo nutricionista (ex.: a listagem) também
	// tiram o badge.
	chatHub.Publish(chat.InboxKey(nutritionist.ID))
	sendSuccess(ctx, gin.H{"message": "ai history marked as seen"})
}

// StreamNutritionistHandler é o SSE do canal do nutricionista: um evento
// "changed" sempre que algum paciente dele usa a IA ou mexe no chat.
func StreamNutritionistHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)
	streamEvents(ctx, chat.InboxKey(nutritionist.ID))
}
