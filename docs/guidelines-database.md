# Guidelines — Banco de Dados (MySQL 8)

Este documento define o modelo de dados do Nutritiouz, convenções e regras para evolução do schema.

---

## 1. Stack e Ambiente

| Item | Valor |
|---|---|
| SGBD | MySQL 8.0.35 |
| Schema | `nutritiouz` |
| Charset | `utf8mb4` |
| Time zone | `UTC` (parse via GORM com `loc=UTC`) |
| Acesso ORM | GORM (Go) |
| Local dev | Docker Compose (`docker-compose.yml` na raiz) |
| Schema canônico | `api/db/tables.sql` |

Para subir o banco localmente:
```bash
docker-compose up -d
```

A conexão é configurada por variáveis de ambiente em `api/.env` (`DB_USER`, `DB_PASS`, `DB_HOST`, `DB_PORT`, `DB_NAME`).

---

## 2. Visão Geral do Modelo

O domínio tem dois atores principais (`User` e `Nutritionist`) e gira em torno do registro de refeições.

```
                              ┌──────────────────┐
                              │   Nutritionist   │
                              └────────┬─────────┘
                                       │ 1
                              ┌────────┴─────────┐
                              │                  │
                  N           │                  │  N
       ┌──────────────────────┘                  └──────────────────────┐
       │                                                                │
       ▼                                                                ▼
┌──────────────────┐         ┌──────────────────┐         ┌──────────────────────────┐
│  PatientInvite   │         │NutritionistPatient│         │NutritionistPatientFood   │
└────────┬─────────┘         └────────┬─────────┘         └──────────┬──────────┬────┘
         │                            │                              │          │
         │ user_email                 │ user_id                      │ patient  │ food
         ▼                            ▼                              ▼          ▼
                              ┌──────────────────┐         ┌──────────────────┐
                              │       User       │         │     UserFood     │
                              └────────┬─────────┘         └────────┬─────────┘
                                       │ 1                          │
                                       │ N                          │
                              ┌────────┴─────────┐                  │
                              │   UserDayMeal    │                  │
                              └────────┬─────────┘                  │
                                       │ 1                          │
                                       │ N                          │
                              ┌────────┴─────────┐ N               1│
                              │     MealFood     ├──────────────────┘
                              └──────────────────┘
```

`UserFood` tem ainda uma bridge N:N com o enum de refeições, `FoodMealType`
(ver 3.11): as tags que o nutricionista atribui a cada alimento. E `User` tem
1:N com `UserWeightHistory` (ver 3.12), o histórico de peso do paciente.
Os valores diários de macronutrientes que o nutricionista define ficam em `PatientNutritionGoal` (ver 3.13,
1:1 com `User`) e os limites de calorias por refeição em `PatientMealCalorieGoal` (ver 3.14, até uma por refeição),
ambas com FK para `User` e `Nutritionist`. O limite de calorias do dia não é gravado: é a
soma dos limites das quatro refeições. As anotações de como montar cada refeição ficam em
`PatientMealNote` (ver 3.15, até uma por refeição), com as mesmas FKs. As substituições entre
alimentos prescritos ficam em `PatientFoodSubstitution` (ver 3.16): pares de `UserFood`
gravados nos dois sentidos, por paciente. As mensagens do chat entre os dois ficam em
`ChatMessage` (ver 3.17), com FK para `Nutritionist` e `User` mas **sem** FK para
`NutritionistPatient`: a conversa é o par e sobrevive ao desvínculo.

---

## 3. Tabelas

### 3.1 `User`
Cadastro do usuário final (paciente).

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `name` | NVARCHAR(256) | |
| `email` | NVARCHAR(256) | UNIQUE |
| `password` | NVARCHAR(256) | hash (nunca plain text) |
| `height` | INT | cm |
| `weight` | DECIMAL(5,1) | kg, uma casa decimal (era INT até a migration 004) |
| `calories_burned` | INT | gasto diário estimado |
| `activity_level` | TINYINT | enum (`UserActivityLevel`) |
| `gender` | TINYINT | enum (`UserGenderType`) |
| `goal` | TINYINT | enum (`UserGoal`) |
| `diet_type` | TINYINT | enum (`UserDietType`) |
| `allergies` | NVARCHAR(999), NULL | texto livre |
| `country` | NVARCHAR(99) | |
| `birth_date` | DATETIME | |
| `created_at` | DATETIME | |

### 3.2 `UserFood`
Catálogo de alimentos. Cada linha pode ter sido criada por um usuário ou por um nutricionista.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `name` | NVARCHAR(256) | |
| `weight` | INT | gramas para o macro abaixo |
| `calories` | INT | |
| `protein` | INT | gramas |
| `carbs` | INT | gramas |
| `fats` | INT | gramas |
| `created_by` | INT | id do criador (user ou nutritionist) |
| `created_at` | DATETIME | |

Índice: `idx_created_by (created_by)`.

**Observação:** `created_by` é um id "polimórfico" (pode apontar para `User.id` ou `Nutritionist.id`). Por isso **não há FK direta**. Cuidado ao interpretar — o lado de consumo (handler) decide o contexto.

### 3.3 `UserDayMeal`
Uma refeição (café, almoço, lanche, jantar) de um usuário em um dia específico.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `type` | TINYINT | enum (`MealType`: 1=Café, 2=Almoço, 3=Lanche, 4=Jantar) |
| `user_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `day` | DATE | |

Constraint: `UNIQUE (user_id, day, type)` — um usuário não tem duas refeições do mesmo tipo no mesmo dia.

### 3.4 `MealFood`
Junção N:N entre refeição e alimento, com quantidade.

| Coluna | Tipo | Notas |
|---|---|---|
| `meal_id` | INT, FK → `UserDayMeal.id` | ON DELETE CASCADE, PK composta |
| `food_id` | INT, FK → `UserFood.id` | PK composta |
| `quantity` | INT | porções |

### 3.5 `UserAiHistory`
Histórico de interações com a IA por usuário. Gravado por `saveAIHistory` **depois**
de uma resposta válida do modelo — consultas que falharam não deixam registro, e
`GetFoodMacroHandler` não grava nada.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `user_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `type` | TINYINT | 1=sugestão 2=substituição 3=equivalência calórica 4=registro por foto 5=registro por descrição |
| `input` | TEXT | JSON do corpo da requisição, com o formato próprio de cada tipo. Em 4 e 5: `text` (só descrição), `mealType`, `day` e `registered` (o que o paciente salvou depois de revisar) |
| `user_context` | TEXT, NULL | JSON do perfil enviado ao modelo (`buildUserProfile`) |
| `output` | TEXT | JSON da resposta da IA, no formato que `ai/prompt.go` exige |
| `chosen_item_index` | TINYINT, NULL | Índice (base 0) do item do `output` que o paciente clicou, só em substituições (type=2). NULL = nenhum escolhido. Gravado por `PUT /ai/history/:id/choice` (migration `010-ai-history-chosen-item.sql`) |
| `model` | VARCHAR(64), NULL | Modelo que respondeu, como a OpenAI o devolve (pode ser um *snapshot* datado). Esta coluna e as seguintes vêm da migration `012-ai-call-metrics.sql` e ficam NULL nas interações anteriores |
| `prompt_version` | VARCHAR(32), NULL | `ai.PromptVersion`, atualizada a cada mudança de *prompt* |
| `input_tokens`, `output_tokens`, `reasoning_tokens` | INT, NULL | Tokens cobrados, somando as retentativas; os de raciocínio já estão em `output_tokens` |
| `latency_ms` | INT, NULL | Da primeira tentativa até a última resposta, incluindo a espera entre retentativas |
| `attempts` | TINYINT, NULL | Chamadas feitas ao modelo |
| `created_at` | DATETIME | |

`INDEX idx_uah_user_created (user_id, created_at)`.

Os formatos de `input` e `output` são contrato com `mapAiHistoryRow`: uma linha em
formato divergente não quebra a leitura, ela renderiza **em branco** na tela. Vale
lembrar disso ao mexer nos *prompts* ou no seed.

Os tipos 4 e 5 **não** passam por `saveAIHistory`: a análise fica em `UserAiDraft` (3.18) e só
vira linha aqui quando o paciente salva a refeição, com `created_at` = hora do salvamento.

### 3.6 `Nutritionist`
Cadastro de nutricionistas.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `name` | NVARCHAR(256) | |
| `email` | NVARCHAR(256) | UNIQUE |
| `password` | NVARCHAR(256) | hash |
| `phone` | NVARCHAR(20) | |
| `crn` | NVARCHAR(20) | UNIQUE — registro profissional |
| `created_at` | DATETIME | |

### 3.7 `NutritionistPatient`
Relação confirmada entre nutricionista e paciente.

| Coluna | Tipo | Notas |
|---|---|---|
| `nutritionist_id` | INT, FK | PK composta, ON DELETE CASCADE |
| `user_id` | INT, FK | PK composta, **UNIQUE**, ON DELETE CASCADE |
| `created_at` | DATETIME | |
| `ai_history_seen_at` | DATETIME, NULL | Última vez que o nutricionista abriu a aba Histórico de IA do paciente. NULL = nunca abriu (migration `009-ai-history-seen.sql`) |

**Cardinalidade: 1 nutricionista → N pacientes, 1 usuário → no máximo 1 nutricionista.**
O `UNIQUE KEY unique_patient_nutritionist (user_id)` é o que garante o lado "1"
— a PK composta sozinha só impede o par duplicado. A regra é reforçada no
código em `SendInviteHandler` e `RespondInviteHandler`
(`api/handler/patient-handler.go`), que respondem `409` em vez de deixar
estourar a violação de índice.

O vínculo é criado ao aceitar um convite e desfeito por
`DELETE /user/nutritionist` (paciente) ou `DELETE /nutritionist/patients/:id`
(nutricionista). Desvincular apaga junto as linhas de
`NutritionistPatientFood` daquele par, as substituições entre esses alimentos
(`PatientFoodSubstitution`), os limites do paciente
(`PatientNutritionGoal` e `PatientMealCalorieGoal`) e as anotações das
refeições (`PatientMealNote`); `Consultation` é preservada como histórico.

`ai_history_seen_at` alimenta o badge de uso novo da IA na lista de pacientes e na aba
Histórico de IA: contam as interações de `UserAiHistory` com `created_at` posterior a ela (com
NULL, todas). Fica **no vínculo**, e não numa tabela à parte, porque é por par e deve sumir com
ele: um novo vínculo nasce com NULL. É gravada quando a aba termina de carregar
(`POST /nutritionist/patients/:id/ai-history/seen`).

### 3.8 `PatientInvite`
Convites enviados por nutricionistas a usuários (por e-mail).

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `user_email` | NVARCHAR(256) | indexado com `status` |
| `status` | TINYINT | enum: 1=Pending, 2=Accepted, 3=Rejected; default 1 |
| `created_at` | DATETIME | |

Índice: `idx_invite_email_status (user_email, status)`.

### 3.9 `NutritionistPatientFood`
Alimentos prescritos por um nutricionista a um paciente específico.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `patient_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `food_id` | INT, FK → `UserFood.id` | ON DELETE CASCADE |
| `created_at` | DATETIME | |

Índices: `idx_npf_nutritionist`, `idx_npf_patient`, `idx_npf_food`.

### 3.10 `AiHistoryFeedback`
Avaliação e comentário do nutricionista sobre uma interação do paciente com a IA.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `ai_history_id` | INT, FK → `UserAiHistory.id` | ON DELETE CASCADE |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `rating` | TINYINT, NULL | 1=concordo 2=discordo. NULL = só comentário |
| `comment` | TEXT, NULL | |
| `read_at` | DATETIME, NULL | NULL = o paciente ainda não leu |
| `created_at` | DATETIME | |
| `updated_at` | DATETIME | |

`UNIQUE KEY unique_feedback_per_interaction (ai_history_id, nutritionist_id)`,
`INDEX idx_ahf_nutritionist (nutritionist_id)`.

Quatro decisões de modelagem que valem registro:

- **Uma coluna só para a avaliação**, e não dois booleanos. Concordar e discordar
  ficam mutuamente exclusivos por construção, sem estado inválido possível.
- **O índice único é a garantia real** de um feedback por nutricionista e interação.
  A checagem no handler existe para dar erro melhor; quem impede a linha duplicada
  sob concorrência é o banco, e `TranslateError` transforma a violação em
  `gorm.ErrDuplicatedKey`.
- **`read_at` mora aqui**, não numa tabela de leitura, porque só existe um leitor
  possível: um paciente tem no máximo um nutricionista, logo uma interação tem no
  máximo um feedback. Editar o feedback zera a coluna, e é isso que faz o aviso
  reaparecer para o paciente.
- **`comment` é TEXT e não NVARCHAR** — ver seção 4: `nvarchar` no MySQL 8 é
  utf8mb3 e não guarda emoji, que é justamente o tipo de coisa que aparece em
  texto livre.

Esta é uma das **poucas tabelas do schema com `updated_at`** (as outras são
`PatientNutritionGoal`, 3.13, `PatientMealNote`, 3.15, e `ChatMessage`, 3.17). O desvio é deliberado: a tela do paciente mostra a
data do feedback, e depois de uma edição `created_at` estaria mentindo.

### 3.11 `FoodMealType`
Tags de refeição de um alimento — em quais refeições (café, almoço, lanche, jantar)
o alimento se encaixa. O nutricionista as define ao prescrever; ordenam o registro
em lote do paciente (alimentos com a tag da refeição-alvo vêm primeiro), mas não o
restringem. A tag **não** é exibida ao paciente.

Do lado do nutricionista, as tags aparecem em cada alimento da tela **Alimentos do
paciente** e filtram a lista pelos chips de refeição: um alimento com várias tags
aparece em todos os filtros delas. Todo alimento prescrito precisa de ao menos uma
tag: a API recusa criar ou editar sem nenhuma (`validatePrescribedMealTypes`). Só
alimentos prescritos antes dessa regra podem estar sem tag; esses só aparecem com a
lista sem filtro. Alimentos registrados pelo paciente seguem sem tag.

| Coluna | Tipo | Notas |
|---|---|---|
| `food_id` | INT, FK → `UserFood.id` | ON DELETE CASCADE, PK composta |
| `meal_type` | TINYINT | enum `MealType` (1..4), PK composta |

Junção N:N entre `UserFood` e o enum `MealType`. A PK composta `(food_id, meal_type)`
impede tags duplicadas por alimento. Populada em `attachMealTypes`
(`api/handler/meal-handler.go`) com uma única query; gravada por
`replaceFoodMealTypes` (`api/handler/nutritionist-food-handler.go`).

### 3.12 `UserWeightHistory`
Histórico de peso do paciente, com **no máximo um registro por dia**. Alimenta a
tela `/historico-peso`.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `user_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `weight` | DECIMAL(5,1) | kg, mesma precisão de `User.weight` |
| `source` | TINYINT | enum `WeightEntrySource`: 1=peso inicial, 2=alteração do paciente |
| `created_at` | DATETIME | |

`INDEX idx_uwh_user_created (user_id, created_at)`.

Decisões de modelagem:

- **Um registro por dia.** O paciente pode alterar o peso quantas vezes quiser, mas
  a primeira alteração do dia cria o registro e as seguintes só o atualizam, com o
  peso e a hora mais recentes (`saveDailyWeight`). O dia vira à meia-noite de
  Brasília, como o diário (RN-19). Não há coluna de data nem índice único: a
  unicidade vem da linha do usuário travada (`SELECT ... FOR UPDATE`) durante a
  checagem, então dois saves simultâneos não criam dois registros no mesmo dia.
- **`source` separa o peso inicial das alterações.** Serve à tela, que marca o ponto
  de partida do gráfico. Corrigir o peso no mesmo dia do cadastro atualiza o
  registro inicial, que continua com `source = 1`. O enum deixa espaço para um
  futuro `3` (peso registrado em consulta pelo nutricionista), hoje fora do histórico.
- **O registro nasce na mesma transação que muda `User.weight`** (`applyUserUpdate`,
  `applyWeightUpdate`, `CreateUserHandler`, `CreatePatientHandler`), então o
  histórico e o peso atual não divergem. Salvar o mesmo peso (comparado já
  arredondado a uma casa) não mexe no histórico.
- **Carga inicial:** a migration 004 grava um peso inicial por usuário existente com
  a data da migração, e não a do cadastro — o peso atual pode ter sido editado
  depois do cadastro sem deixar rastro.

### 3.13 `PatientNutritionGoal`
Valores diários de macronutrientes que o nutricionista define para o paciente,
**uma linha por paciente**. Toda coluna de valor é opcional: NULL quer dizer
"não definido", e o app do paciente esconde o valor. Não há coluna de limite de
calorias do dia — ele é derivado dos limites por refeição (3.14).

| Coluna | Tipo | Notas |
|---|---|---|
| `patient_id` | INT, PK, FK → `User.id` | ON DELETE CASCADE |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `protein` | INT, NULL | gramas/dia |
| `carbs` | INT, NULL | gramas/dia |
| `fats` | INT, NULL | gramas/dia |
| `updated_at` | DATETIME | gravado em UTC pelo handler |

Decisões de modelagem:

- **Só o valor atual, sem histórico.** Dias passados mostram os valores vigentes.
- **Gravada junto com `PatientMealCalorieGoal`.** `PUT /nutritionist/patients/:id/goals`
  substitui todos os limites numa transação (`saveNutritionGoals`,
  `api/handler/nutrition-goal-handler.go`): *upsert* desta linha, apaga os limites por
  refeição e insere os enviados.
- **Apagada no desvínculo** (`unlinkPatient` → `deleteNutritionGoals`), junto com os
  limites por refeição, para os valores não sobreviverem ao fim do acompanhamento.

### 3.14 `PatientMealCalorieGoal`
Limite de calorias de uma refeição do paciente, **no máximo um por tipo de refeição**.
Refeição sem linha = sem limite.

| Coluna | Tipo | Notas |
|---|---|---|
| `patient_id` | INT, FK → `User.id` | ON DELETE CASCADE, PK composta |
| `meal_type` | TINYINT | enum `MealType` (1..4), PK composta |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `calories` | INT | kcal da refeição |

A PK composta `(patient_id, meal_type)` impede dois limites para a mesma refeição. Os
intervalos aceitos (tipo 1..4, 1..10000 kcal; 1..1000 g nos macros de 3.13) e a checagem de tipo duplicado
ficam em `validateNutritionGoals`, que responde `400`.

Decisões de modelagem:

- **O limite de calorias do dia é derivado, não gravado.** É a soma das quatro linhas
  do paciente e só existe quando as quatro refeições têm limite; com alguma faltando,
  não há limite do dia e o paciente segue com a própria estimativa. A soma é feita
  em `dailyCaloriesFromMeals` (`api/handler/nutrition-goal-handler.go`) a cada leitura
  e gravação e sai na API como `dailyCalories`, somente leitura. Assim o limite do dia
  nunca diverge dos limites por refeição.
- **Separado de `User.calories_burned`.** O limite do dia, quando existe, tem
  prioridade sobre a estimativa do paciente no diário, no dashboard e no histórico de
  refeições visto pelo nutricionista. O paciente atualizar peso ou perfil mexe só em
  `calories_burned` e nunca afeta os limites.
- **Só o valor atual, sem histórico.** Dias passados mostram o limite vigente.

### 3.15 `PatientMealNote`
Anotação do nutricionista sobre como o paciente deve montar uma refeição, em texto
livre (ex.: "100g de proteína; 60g de arroz ou macarrão; 50g de feijão"), **no
máximo uma por tipo de refeição**. Refeição sem linha = sem anotação.

| Coluna | Tipo | Notas |
|---|---|---|
| `patient_id` | INT, FK → `User.id` | ON DELETE CASCADE, PK composta |
| `meal_type` | TINYINT | enum `MealType` (1..4), PK composta |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `notes` | TEXT | até 2000 caracteres (`schemas.MealNoteMaxLength`), com quebras de linha |
| `updated_at` | DATETIME | gravado em UTC pelo handler |

Decisões de modelagem:

- **Tabela própria, e não coluna em `PatientMealCalorieGoal`.** A anotação existe sem
  limite de calorias e vice-versa: lá `calories` é NOT NULL e a contagem de linhas
  define o limite do dia, e o `PUT /goals` substitui tudo. Aqui o `PUT` é por refeição
  (`/meal-notes/:mealType`) e não mexe nos limites.
- **`text`, não `nvarchar`.** `nvarchar` no MySQL 8 é utf8mb3 e não guarda emoji.
- **Sem linha vazia.** O handler tira os espaços das pontas (`normalizeMealNote`) e,
  se o texto ficar vazio, apaga a linha em vez de gravar `''`.
- **Apagada no desvínculo** (`unlinkPatient` → `deleteMealNotes`), como os limites.
- **Só o valor atual, sem histórico.**

### 3.16 `PatientFoodSubstitution`
Substituições que o nutricionista define entre alimentos prescritos ao paciente (ex.: carne ↔
peixe): o paciente pode trocar um pelo outro na refeição. A ligação é de mão dupla e **vale só
para aquele paciente**.

| Coluna | Tipo | Notas |
|---|---|---|
| `patient_id` | INT, FK → `User.id` | ON DELETE CASCADE, PK composta |
| `food_id` | INT, FK → `UserFood.id` | ON DELETE CASCADE, PK composta |
| `substitute_id` | INT, FK → `UserFood.id` | ON DELETE CASCADE, PK composta |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `created_at` | DATETIME | |

A PK composta `(patient_id, food_id, substitute_id)` impede o mesmo par duas vezes; o
`clause.OnConflict{DoNothing: true}` de `addFoodSubstitutes` (no MySQL, um `ON DUPLICATE KEY
UPDATE` sem efeito) torna o religar idempotente. Os índices das
FKs (`food_id`, `substitute_id`, `nutritionist_id`) são criados pelo MySQL.

Decisões de modelagem:

- **Gravada nos dois sentidos**, e não uma linha por par. Ligar carne e peixe grava
  `(carne, peixe)` e `(peixe, carne)` na mesma transação, então ler as substituições de um
  alimento é só `WHERE patient_id = ? AND food_id = ?`, sem `OR` nem `CASE`. A remoção apaga as
  duas linhas num statement só (`removeFoodSubstitute`). Uma coluna canônica (`food_id <
  substitute_id`) economizaria metade das linhas, mas o MySQL não aceita `CHECK` em coluna com
  ação de FK, e a leitura ficaria mais cara.
- **`patient_id` na chave**, e não só o par de alimentos. O mesmo `UserFood` pode aparecer para
  mais de um paciente (a busca do nutricionista reaproveita prescrições), e a ligação feita
  para um não pode valer para o outro.
- **Só alimentos prescritos ao paciente.** `addFoodSubstitutes` recusa (`404`) um id que não
  está em `NutritionistPatientFood` daquele par. Como o `UserFood` sobrevive à remoção da
  prescrição quando está em refeições, a cascata da FK não basta: `DeletePatientFoodHandler`
  apaga as ligações do alimento na mesma transação da ponte (`deleteFoodSubstitutions`), e a
  leitura do paciente (`loadFoodSubstitutes`) ainda filtra os dois lados pelos prescritos.
- **Apagada no desvínculo** (`unlinkPatient` → `deletePatientFoodSubstitutions`), junto com as
  prescrições que ela liga.

### 3.17 `ChatMessage`
Mensagem livre do chat entre o nutricionista e o paciente. O feedback sobre a IA continua em
`AiHistoryFeedback` (3.10); a timeline do chat junta as duas tabelas na leitura.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `nutritionist_id` | INT, FK → `Nutritionist.id` | ON DELETE CASCADE |
| `patient_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `sender` | TINYINT | enum `ChatSender`: 1=paciente 2=nutricionista |
| `body` | TEXT | até 2000 caracteres (runas), sem espaços nas pontas; validado no handler |
| `read_at` | DATETIME, NULL | NULL = o destinatário ainda não leu |
| `created_at` | DATETIME | gravado em UTC pelo handler |
| `updated_at` | DATETIME | gravado em UTC pelo handler; maior que `created_at` = editada |

`INDEX idx_cm_pair_created (nutritionist_id, patient_id, created_at)`. Criada pela migration
`008-chat-messages.sql`.

Decisões de modelagem:

- **Sem FK para `NutritionistPatient`**, de propósito. As mensagens **ficam no banco depois do
  desvínculo** (ao contrário do feedback sobre a IA, apagado em `unlinkPatient`) e ficam
  inacessíveis porque toda leitura do chat exige o vínculo ativo; se o mesmo par voltar a se
  vincular, a conversa reaparece. As FKs para `Nutritionist` e `User` só limpam as mensagens
  quando uma das contas é excluída.
- **`read_at` na própria linha**, como em `AiHistoryFeedback`: cada mensagem tem um único
  destinatário (o lado oposto ao `sender`). Só alimenta o badge de quem recebe — não há recibo
  de leitura para quem enviou. Editar **não** zera a coluna: corrigir uma mensagem não gera nova
  notificação.
- **Exclusão física**, sem *soft delete*: a mensagem apagada some para os dois lados.
- **`body` é TEXT e não NVARCHAR** — mesmo motivo de `AiHistoryFeedback.comment`: emoji.
- **Um índice para lista e contagem.** Toda leitura filtra pelo par e ordena por data; o índice
  `(nutritionist_id, patient_id, created_at)` cobre a timeline (as 500 mais recentes) e a
  contagem de não lidas.

### 3.18 `UserAiDraft`
Rascunho da análise por foto ou por descrição, que espera o paciente salvar o resultado
(migration `011-ai-drafts.sql`). `/ai/food/photo` e `/ai/food/text` gravam aqui (`saveAIDraft`)
e devolvem o `draftId`; `POST /meal/food/batch/new` com `aiDraftId` move a linha para
`UserAiHistory` na mesma transação dos alimentos (`promoteAIDraft`) e a apaga. Descartar a revisão
não avisa o servidor: o rascunho vence em 24h e é apagado na próxima análise do mesmo paciente.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `user_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `type` | TINYINT | 4=foto 5=descrição (mesmos valores de `UserAiHistory.type`) |
| `input` | TEXT | JSON: `{}` na foto (a imagem não é guardada), `{ "text" }` na descrição |
| `output` | TEXT | JSON da análise como o paciente recebeu (`FoodPhotoResponse`, sem o `draftId`) |
| `model` … `attempts` | | Métricas da análise, as mesmas de `UserAiHistory` (3.5), copiadas para lá ao salvar |
| `created_at` | DATETIME | |

`INDEX idx_uad_user_created (user_id, created_at)`.

- **Tabela separada, e não uma flag em `UserAiHistory`**: assim nenhuma leitura do histórico, dos
  badges do nutricionista ou do chat precisa filtrar o que ainda não foi salvo.
- **A resposta da IA vem do servidor**, não do app: o paciente só escolhe salvar e o que salvar.

---

## 4. Convenções de Nomenclatura

| Elemento | Convenção | Exemplo |
|---|---|---|
| Tabela | `PascalCase`, singular | `User`, `UserDayMeal` |
| Coluna | `snake_case` | `birth_date`, `created_at` |
| PK | Sempre `id` (exceto PKs compostas) | |
| FK | `<entidade>_id` | `user_id`, `nutritionist_id` |
| Índice | `idx_<contexto>` | `idx_invite_email_status` |
| Unique | `unique_<contexto>` | `unique_email` |

**Atenção:** o GORM, por default, pluraliza nomes de tabela e usa `snake_case`. Aqui usamos nomes `PascalCase` singulares — por isso **toda query GORM usa `db.Table(tables.X)`** com a constante de `db/tables.go`.

---

## 5. Mapeamento Tabela ↔ Struct

| Tabela | Struct Go | Arquivo |
|---|---|---|
| `User` | `schemas.User` | `api/schemas/user.go` |
| `UserFood` | `schemas.UserFood` | `api/schemas/food.go` |
| `UserDayMeal` | `schemas.UserDayMeal` | `api/schemas/user-meal.go` |
| `MealFood` | `schemas.MealFood` | `api/schemas/meal-food.go` |
| `Nutritionist` | `schemas.Nutritionist` | `api/schemas/nutritionist.go` |
| `NutritionistPatient` | `schemas.NutritionistPatient` | `api/schemas/nutritionist-patient.go` |
| `PatientInvite` | `schemas.PatientInvite` | `api/schemas/patient-invite.go` |
| `NutritionistPatientFood` | `schemas.NutritionistPatientFood` | `api/schemas/nutritionist-patient-food.go` |
| `FoodMealType` | `schemas.FoodMealType` | `api/schemas/food-meal-type.go` |
| `UserWeightHistory` | `schemas.UserWeightHistory` | `api/schemas/user-weight-history.go` |
| `PatientNutritionGoal` | `schemas.PatientNutritionGoal` | `api/schemas/patient-nutrition-goal.go` |
| `PatientMealCalorieGoal` | `schemas.PatientMealCalorieGoal` | `api/schemas/patient-nutrition-goal.go` |
| `PatientMealNote` | `schemas.PatientMealNote` | `api/schemas/patient-meal-note.go` |
| `PatientFoodSubstitution` | `schemas.PatientFoodSubstitution` | `api/schemas/patient-food-substitution.go` |
| `ChatMessage` | `schemas.ChatMessage` | `api/schemas/chat-message.go` |
| `UserAiDraft` | `schemas.UserAiDraft` | `api/schemas/user-ai-draft.go` |

Os nomes das tabelas estão centralizados como constantes em `api/db/tables.go`. **Use sempre essas constantes** — nunca strings literais.

---

## 6. Enums

Enums são `TINYINT` no banco e `uint8` em Go. Constantes em `api/schemas/`:

| Enum | Arquivo | Valores |
|---|---|---|
| `MealType` | `meal-type.go` | 1=Breakfast, 2=Lunch, 3=Snack, 4=Dinner |
| `UserGenderType` | `user-gender-type.go` | — |
| `UserActivityLevel` | `user-activity-level-type.go` | — |
| `UserGoal` | `user-goal-type.go` | — |
| `UserDietType` | `user-diet-type.go` | — |
| `InviteStatus` | `patient-invite.go` | 1=Pending, 2=Accepted, 3=Rejected |
| `WeightEntrySource` | `user-weight-history.go` | 1=Initial, 2=PatientUpdate |
| `ChatSender` | `chat-sender-type.go` | 1=Patient, 2=Nutritionist |

**Regra:** ao adicionar um novo valor de enum, **nunca renumerar** os existentes — apenas adicionar o próximo número. Linhas antigas continuam válidas.

---

## 7. Integridade Referencial

- **ON DELETE CASCADE** é usado quando a entidade filha não tem razão de existir sem o pai (refeições de um usuário deletado, alimentos prescritos de um paciente removido).
- **Sem ON DELETE CASCADE** em `MealFood → UserFood`: alimentos do catálogo são preservados mesmo se uma refeição que os referencia for deletada (a CASCADE acontece pelo lado de `meal_id`).
- `UserFood.created_by` **não** tem FK (id polimórfico).

---

## 8. Datas e Time Zone

- Todas as colunas `DATETIME` são armazenadas em **UTC**.
- A conexão GORM usa `loc=UTC` na DSN.
- O frontend e o backend convertem para `pt-BR` apenas na camada de apresentação.
- `created_at` é sempre preenchido pelo backend (não delegar ao banco) para garantir consistência com `services.GetCurrentTime()` (testabilidade).

---

## 9. Senhas

- **Sempre** armazenadas como hash (bcrypt ou equivalente).
- A coluna `password` em todos os schemas tem tag `json:"-"` — nunca retornar para o cliente.
- DTOs `*Response` omitem o campo `Password`.

---

## 10. Evoluindo o Schema

Não há mecanismo automatizado de migrations versionadas. Fluxo manual:

1. **Editar `api/db/tables.sql`** com a alteração (CREATE/ALTER).
2. **Atualizar a struct** correspondente em `api/schemas/`.
3. Se for tabela nova, **adicionar constante** em `api/db/tables.go`.
4. **Escrever o `ALTER TABLE` em `api/db/migrations/NNN-descricao.sql`**, numerado
   em sequência. `tables.sql` só roda no init do container (volume `db_data`
   vazio), então bancos que já existem precisam do script avulso.
5. Aplicar a migration no banco local (`mysql ... < api/db/migrations/NNN-...sql`).
6. Em produção, executar a migration antes do deploy do código novo.
7. Documentar a mudança no PR.

Uma migration que cria constraint deve começar por uma consulta de
pré-checagem, para o operador saber se os dados existentes já violam a regra
antes do `ALTER` falhar — ver `001-one-nutritionist-per-user.sql` como modelo.

**Antes de uma alteração quebrar produção:**
- Adições de coluna devem ser nullable ou ter default.
- Renomeações: criar nova coluna, popular, e remover a antiga em release subsequente.
- Remoções: deprecar primeiro, remover apenas após nenhum código mais ler a coluna.

---

## 11. Performance e Índices

Índices já existentes:
- `User.email` — UNIQUE (login)
- `UserFood.created_by` — busca de alimentos por criador
- `Nutritionist.email`, `Nutritionist.crn` — UNIQUE
- `UserDayMeal (user_id, day, type)` — UNIQUE composta, acelera a busca da refeição do dia
- `PatientInvite (user_email, status)` — listagem de convites pendentes do usuário
- `NutritionistPatient (user_id)` — UNIQUE, garante 1 nutricionista por usuário
- `NutritionistPatientFood (nutritionist_id)`, `(patient_id)`, `(food_id)` — listagens cruzadas
- `UserWeightHistory (user_id, created_at)` — histórico do paciente e o registro do dia
- `PatientNutritionGoal (patient_id)` e `PatientMealCalorieGoal (patient_id, meal_type)` — PKs, cobrem a leitura dos limites do paciente
- `PatientMealNote (patient_id, meal_type)` — PK, cobre a leitura das anotações do paciente
- `PatientFoodSubstitution (patient_id, food_id, substitute_id)` — PK, cobre a leitura das substituições de um alimento e a do paciente inteiro
- `ChatMessage (nutritionist_id, patient_id, created_at)` — timeline do chat do par e contagem de não lidas

**Antes de adicionar um novo índice:**
- Verifique se a query realmente está lenta (EXPLAIN).
- Índices têm custo de escrita — não crie por precaução.

---

## 12. Backup e Dados Sensíveis

- O volume Docker `db_data` é apenas para desenvolvimento — **não tem backup automático**.
- Em produção, configurar backups regulares via ferramenta externa (mysqldump, snapshots de disco, etc.).
- **Nunca** exportar dumps com dados reais para ambientes de teste sem anonimizar `email`, `name`, `phone`, `crn`, `password`.

---

## 13. Acesso Direto vs ORM

- Operações CRUD simples: GORM via `config.GetDB().Table(tables.X)`.
- Queries complexas (joins múltiplos, agregações): pode usar `db.Raw(...)` ou `db.Exec(...)` quando o GORM dificultar — documentar no comentário acima.
- **Nunca** concatenar strings SQL com input do usuário. Sempre placeholders (`?`).
