package schemas

import "time"

// UserAiDraft guarda uma análise da IA que ainda depende de o paciente salvar
// o resultado: o registro de refeição por foto ou por descrição. Ao salvar, a
// linha vira uma UserAiHistory e é apagada; se ele descartar, ela só expira.
// Assim o histórico do nutricionista mostra apenas o que foi de fato
// registrado, e a resposta da IA que ele vê é a que o servidor recebeu, não
// uma cópia enviada pelo app.
type UserAiDraft struct {
	ID     uint          `json:"id"`
	UserID uint          `json:"userId"`
	Type   AIHistoryType `json:"type" gorm:"column:type"`
	Input  string        `json:"input"`
	Output string        `json:"output"`
	// Métricas da análise, que passam ao histórico quando o paciente salva.
	AiCallMetrics `gorm:"embedded"`
	CreatedAt     time.Time `json:"createdAt"`
}
