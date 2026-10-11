package schemas

import "time"

// WeightEntrySource diz de onde veio um registro do histórico de peso: do
// cadastro ou de uma alteração feita pelo paciente. A tela usa a origem para
// marcar o ponto de partida do gráfico.
type WeightEntrySource uint8

const (
	// WeightEntryInitial é o peso do cadastro (ou da carga da migration 004).
	WeightEntryInitial WeightEntrySource = 1
	// WeightEntryPatientUpdate é uma alteração feita pelo paciente (perfil ou histórico).
	WeightEntryPatientUpdate WeightEntrySource = 2
)

type UserWeightHistory struct {
	ID        uint              `json:"id"`
	UserID    uint              `json:"userId"    gorm:"column:user_id"`
	Weight    float64           `json:"weight"`
	Source    WeightEntrySource `json:"source"    gorm:"column:source"`
	CreatedAt time.Time         `json:"createdAt" gorm:"column:created_at"`
}

// WeightHistoryResponse traz os registros em ordem cronológica, no máximo um
// por dia.
type WeightHistoryResponse struct {
	Entries []UserWeightHistory `json:"entries"`
}
