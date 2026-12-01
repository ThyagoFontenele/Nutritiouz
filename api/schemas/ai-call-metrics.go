package schemas

// AiCallMetrics registra como a resposta da IA de uma interação foi obtida:
// o modelo que respondeu, a versão dos prompts, os tokens cobrados (somando as
// retentativas), a latência da primeira tentativa até a última resposta e o
// número de tentativas. Ponteiros porque as interações anteriores à migração
// 012 não têm esses dados (NULL).
type AiCallMetrics struct {
	Model           *string `json:"model"           gorm:"column:model"`
	PromptVersion   *string `json:"promptVersion"   gorm:"column:prompt_version"`
	InputTokens     *int    `json:"inputTokens"     gorm:"column:input_tokens"`
	OutputTokens    *int    `json:"outputTokens"    gorm:"column:output_tokens"`
	ReasoningTokens *int    `json:"reasoningTokens" gorm:"column:reasoning_tokens"`
	LatencyMs       *int    `json:"latencyMs"       gorm:"column:latency_ms"`
	Attempts        *int    `json:"attempts"        gorm:"column:attempts"`
}
