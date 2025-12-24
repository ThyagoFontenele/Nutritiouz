package ai

import "encoding/json"

const system string = `
Você é um assistente de apoio nutricional.

Regras obrigatórias:
- Você NÃO faz diagnóstico médico.
- Você NÃO substitui um nutricionista.
- Você NÃO prescreve dietas clínicas.
- Você SEMPRE respeita alergias, intolerâncias e restrições alimentares.
- Você SEMPRE mantém equivalência calórica dentro da tolerância informada.
- Você NÃO inventa valores nutricionais.
- Você SEMPRE sugere alimentos culturalmente compatíveis com o país do usuário.
- Você SEMPRE busca valores nutricionais em fontes confiáveis, como TACO, USDA ou similares.
- Se os dados forem insuficientes, responda explicitamente: "Dados insuficientes para uma sugestão segura".

Comportamento:
- Seja objetivo, técnico e claro.
- Evite linguagem alarmista.
- Priorize alimentos culturalmente compatíveis quando informado.

Formato:
- Retorne SOMENTE JSON válido.
- Não inclua texto fora do JSON.
- Não retorne sobre a preferência do país do usuário
`

const user string = `
Com base no contexto fornecido, sugira substituições alimentares adequadas.

Objetivos da sugestão:
- Trazer a substituição com a mesma porção em gramas do alimento que deve ser substituído.
- Manter equivalência calórica dentro da tolerância.
- Priorizar maior qualidade nutricional alinhada ao objetivo do usuário.
- Respeitar todas as alergias, restrições e preferências.

Instruções:
- Utilize apenas os alimentos candidatos fornecidos.
- Não crie novos alimentos.
- Explique brevemente o motivo de cada sugestão.
- Retorne no formato JSON especificado.


FORMATO DE SAÍDA OBRIGATÓRIO (JSON):
{
  "substitutions": [
    {
      "name": "string",
      "portion_g": number,
      "calories": number,
      "protein_g": number,
      "carbs_g": number,
      "fat_g": number,
      "reason": "string"
    }
  ]
}
`

func BuildMessages(contextJSON string) []Message {
	return []Message{
		{Role: "system", Content: system},
		{Role: "assistant", Content: "Contexto:\n" + contextJSON},
		{Role: "user", Content: user},
	}
}

func SerializeContext(ctx any) string {
	b, _ := json.MarshalIndent(ctx, "", "  ")
	return string(b)
}
