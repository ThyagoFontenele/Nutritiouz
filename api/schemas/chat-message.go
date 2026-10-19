package schemas

import "time"

// ChatMessageMaxLength limita o texto de uma mensagem, em runas. Quebras de
// linha são permitidas; o frontend mostra o texto como veio (sem HTML).
const ChatMessageMaxLength = 2000

// ChatMessage é uma mensagem livre entre o nutricionista e o paciente.
//
// A conversa é o par (NutritionistID, PatientID), sem FK para o vínculo: as
// mensagens ficam no banco depois do desvínculo, inacessíveis, porque toda
// leitura exige o vínculo ativo.
//
// ReadAt vive na própria linha porque cada mensagem tem um único destinatário.
// Só alimenta o badge de quem recebe; quem enviou nunca sabe se foi lida.
type ChatMessage struct {
	ID             uint       `json:"id"`
	NutritionistID uint       `json:"nutritionistId" gorm:"column:nutritionist_id"`
	PatientID      uint       `json:"patientId"      gorm:"column:patient_id"`
	Sender         ChatSender `json:"sender"`
	Body           string     `json:"body"`
	ReadAt         *time.Time `json:"readAt"         gorm:"column:read_at"`
	CreatedAt      time.Time  `json:"createdAt"`
	// autoUpdateTime:false porque o GORM sobrescreveria com time.Now() local; o
	// horário vem de services.GetCurrentTime(), em UTC. Maior que CreatedAt =
	// mensagem editada.
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at;autoUpdateTime:false"`
}

// ChatMessageRequest é o corpo do envio e da edição de uma mensagem.
type ChatMessageRequest struct {
	Text string `json:"text"`
}

// ChatUnreadResponse alimenta o badge do chat. HasNutritionist vem junto para a
// home do paciente decidir se mostra o ícone sem uma segunda requisição; para o
// nutricionista é sempre true (o vínculo já foi checado).
type ChatUnreadResponse struct {
	HasNutritionist bool `json:"hasNutritionist"`
	UnreadCount     int  `json:"unreadCount"`
}
