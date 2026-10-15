package schemas

// ChatSender diz quem escreveu uma mensagem do chat. O feedback sobre a IA
// aparece na timeline sempre como do nutricionista.
type ChatSender uint8

const (
	ChatSenderPatient      ChatSender = 1
	ChatSenderNutritionist ChatSender = 2
)

func (s ChatSender) IsValid() bool {
	return s == ChatSenderPatient || s == ChatSenderNutritionist
}
