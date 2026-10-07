package schemas

import "time"

// WeightEntrySource diz de onde veio um registro do histórico de peso. Só a
// alteração feita pelo próprio paciente conta para a trava semanal: o peso
// inicial não pode impedir quem acabou de se cadastrar de corrigir um valor
// digitado errado.
type WeightEntrySource uint8

const (
	// WeightEntryInitial é o peso do cadastro (ou da carga da migration 004).
	WeightEntryInitial WeightEntrySource = 1
	// WeightEntryPatientUpdate é uma alteração feita pelo paciente no perfil.
	WeightEntryPatientUpdate WeightEntrySource = 2
)

type UserWeightHistory struct {
	ID        uint              `json:"id"`
	UserID    uint              `json:"userId"    gorm:"column:user_id"`
	Weight    float64           `json:"weight"`
	Source    WeightEntrySource `json:"source"    gorm:"column:source"`
	CreatedAt time.Time         `json:"createdAt" gorm:"column:created_at"`
}

// WeightHistoryResponse traz os registros em ordem cronológica e, quando a
// trava semanal está ativa, a partir de quando o peso pode mudar de novo.
type WeightHistoryResponse struct {
	Entries      []UserWeightHistory `json:"entries"`
	NextChangeAt *time.Time          `json:"nextChangeAt"`
}
