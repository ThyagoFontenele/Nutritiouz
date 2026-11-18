# Backend Architecture (Go + Gin + GORM)

Este documento descreve a arquitetura do backend do Nutritiouz: como os componentes se encaixam, o fluxo de uma requisição, e onde cada responsabilidade deve viver.

---

## 1. Stack

| Item | Versão / Valor |
|---|---|
| Go | 1.23 |
| Framework HTTP | Gin |
| ORM | GORM |
| Banco | MySQL 8 |
| Auth | JWT (HS256) em cookie HTTP-only |
| IA | OpenAI (via wrapper interno) |
| Containerização | Docker Compose (apenas para MySQL local) |

---

## 2. Estrutura de Pastas

```
api/
├── main.go                  # Entry point — inicializa config e router
├── go.mod / go.sum          # Dependências
├── .env                     # Variáveis de ambiente (NÃO commitado)
├── config/
│   ├── config.go            # Init global (DB, logger)
│   ├── logger.go            # Wrapper de logger
│   └── init-db.go           # Abertura da conexão MySQL via GORM
├── router/
│   ├── router.go            # Bootstrap do Gin, CORS, listen
│   └── routes.go            # Definição declarativa de todas as rotas
├── middleware/
│   └── requireAuth.go       # RequireAuth, RequireNutritionistAuth, Auth (opcional)
├── handler/                 # Camada HTTP — recebe request, retorna response
│   ├── handler.go
│   ├── response.go
│   ├── auth-handler.go
│   ├── user-handler.go
│   ├── meal-handler.go
│   ├── info-handler.go
│   ├── ai-handler.go
│   ├── nutritionist-handler.go
│   ├── nutritionist-auth-handler.go
│   ├── nutritionist-food-handler.go
│   ├── nutrition-goal-handler.go   # limites do nutricionista (macros, kcal por refeição; kcal do dia = soma)
│   ├── meal-note-handler.go        # anotações do nutricionista sobre como montar cada refeição
│   ├── food-substitution-handler.go # substituições entre alimentos do paciente e a troca na refeição
│   ├── chat-handler.go             # chat nutricionista ↔ paciente: timeline, não lidas, envio/edição/exclusão, stream SSE
│   ├── nutritionist-notification-handler.go # badges do nutricionista por paciente (chat não lido, IA nova) e stream do canal dele
│   └── patient-handler.go
├── schemas/                 # Modelos GORM + DTOs de resposta
│   ├── user.go
│   ├── food.go
│   ├── meal-food.go
│   ├── user-meal.go
│   ├── meal-type.go
│   ├── nutritionist.go
│   ├── nutritionist-patient.go
│   ├── nutritionist-patient-food.go
│   ├── patient-invite.go
│   ├── patient-nutrition-goal.go   # PatientNutritionGoal, PatientMealCalorieGoal, NutritionGoalsDTO
│   ├── patient-meal-note.go        # PatientMealNote, MealNoteDTO, MealNoteMaxLength
│   ├── patient-food-substitution.go # PatientFoodSubstitution e os DTOs das substituições
│   ├── chat-message.go             # ChatMessage, ChatMessageRequest, ChatUnreadResponse, ChatMessageMaxLength
│   ├── chat-sender-type.go         # ChatSender (1=paciente, 2=nutricionista)
│   ├── login.go
│   └── user-*-type.go       # enums
├── validators/              # Validação de payloads de entrada
├── services/
│   └── time.go              # Abstração de "agora" (testabilidade)
├── ai/
│   ├── client.go            # Wrapper do cliente OpenAI
│   ├── prompt.go            # Templates de prompt
│   └── retry.go             # Política de retentativa
├── chat/
│   └── hub.go               # Pub/sub em memória por par (nutricionista, paciente) e por nutricionista (InboxKey) para os streams SSE
└── db/
    ├── tables.go            # Nomes das tabelas como constantes
    └── tables.sql            # Schema SQL canônico
```

---

## 3. Fluxo de uma Requisição

```
HTTP request
    │
    ▼
Gin router (router/router.go)
    │  CORS
    ▼
Routes (router/routes.go)
    │
    ▼
Middleware (middleware/requireAuth.go)
    │  Valida cookie JWT, popula ctx (user/nutritionist/role)
    ▼
Handler (handler/*.go)
    │  Valida entrada via validators/
    │  Acessa DB via config.GetDB()
    ▼
Schemas (GORM models) → MySQL
    │
    ▼
DTO de resposta (schemas/*.ToResponse())
    │
    ▼
JSON response
```

**Regra de ouro:** o handler é fino. Validação fica em `validators/`, acesso a dados usa GORM diretamente sobre os schemas. Quando a regra de negócio crescer, extrair para um pacote de serviço dedicado — não engordar o handler.

---

## 4. Camadas e Responsabilidades

### 4.1 `handler/`
- Recebe `*gin.Context`.
- Faz binding do JSON de entrada (`ctx.ShouldBindJSON`).
- Chama o validator apropriado.
- Executa queries/comandos GORM.
- Converte modelos para DTO (`ToResponse()`).
- Retorna usando os helpers de `response.go`.

**NÃO faz:** lógica de autenticação (delegada ao middleware), parsing de cookies, geração de JWT (vai em `auth-handler.go`).

### 4.2 `schemas/`
- Define **modelos GORM** (tabela do banco).
- Define **DTOs de resposta** (`*Response`) que escondem campos sensíveis (`password`).
- Cada modelo expõe um método `ToResponse()` para conversão segura.
- Enums são `type X uint8` com constantes (`MealTypeBreakfast = 1`, etc.).

**NÃO faz:** lógica de negócio, queries.

### 4.3 `validators/`
- Função por endpoint (ex.: `UserSaveValidator`, `NutritionistSaveValidator`).
- Recebe o struct de entrada e retorna `error` ou um `ErrorReturn` estruturado.
- Centraliza regras como: campos obrigatórios, formato de e-mail, força de senha, faixas válidas (peso, altura), etc.

### 4.4 `middleware/`
Três middlewares disponíveis:

| Middleware | Comportamento |
|---|---|
| `RequireAuth` | Exige cookie `Authorization` válido. Carrega `user` ou `nutritionist` no contexto conforme a role. Bloqueia se não autenticado. |
| `RequireNutritionistAuth` | Exige cookie válido **e** role `nutritionist`. Retorna 403 se autenticado mas não for nutricionista. |
| `Auth` | Variante opcional — popula contexto se houver cookie válido, mas não bloqueia se não houver. Usado em endpoints como `/sessionInfo`. |

A role é lida do claim `role` do JWT. Se ausente, assume `"user"`.

### 4.5 `services/`
Funções auxiliares cross-cutting. Hoje contém apenas `GetCurrentTime()` — abstração para facilitar testes determinísticos de expiração de token.

### 4.6 `ai/`
Wrapper isolado para integração com OpenAI:
- `client.go` — cliente HTTP configurado com a `OPENAI_KEY` do `.env`. `Message.Content` aceita string (texto) ou `[]ContentPart` (texto + imagem, para visão). `NewClientWithTimeout` existe para chamadas lentas: a análise de foto usa 45s, e a descrição e a transcrição usam 30s, em vez dos 15s padrão. `Transcribe` manda um áudio para `/v1/audio/transcriptions` (multipart) e devolve o texto; usa o mesmo `APIError`, então o `Retry` vale para ela também.
- `prompt.go` — templates dos prompts (cálculo de macros, substituição, sugestão, troca calórica, análise de foto do prato, extração dos alimentos de uma descrição em texto).
- `retry.go` — retry exponencial para falhas transitórias.

Os handlers `ai-handler.go`, `ai-food-photo-handler.go`, `ai-food-text-handler.go` e o resumo de consulta consomem este pacote; nada fora de `ai/` deve falar diretamente com a OpenAI.

### 4.7 `config/`
- `Init()` em `config.go` orquestra: carrega `.env`, inicializa logger, abre o DB.
- `GetDB()` retorna a instância singleton de `*gorm.DB`.
- `GetLogger(component string)` retorna um logger nomeado.

---

## 5. Rotas

Todas as rotas estão sob `/api` e declaradas em `router/routes.go`. Resumo por área:

### Auth
| Método | Rota | Middleware |
|---|---|---|
| POST | `/auth/signIn` | — |
| POST | `/auth/logout` | — |
| POST | `/auth/nutritionist/signIn` | — |
| GET | `/sessionInfo` | `Auth` |

### User
| Método | Rota | Middleware |
|---|---|---|
| POST | `/user` | — |
| PUT | `/user` | `RequireAuth` |
| DELETE | `/user` | `RequireAuth` |
| GET | `/user/weight-history` | `RequireAuth` |
| PUT | `/user/weight` | `RequireAuth` — só peso e meta calórica |
| GET | `/user/goals` | `RequireAuth` — limites de calorias e macros que o nutricionista definiu para o paciente logado, no formato `NutritionGoalsDTO` (com `dailyCalories` calculado) |
| GET | `/user/meal-notes` | `RequireAuth` — anotações do nutricionista sobre como montar cada refeição, `[{ mealType, notes }]` ordenado por refeição; `[]` sem nenhuma |
| GET | `/user/food-substitutes` | `RequireAuth` — substituições que o nutricionista definiu, `[{ foodId, substitutes: [FoodDTO] }]`; só pares com os dois alimentos ainda prescritos; `[]` sem nenhuma |
| GET | `/user/invites` | `RequireAuth` |
| PUT | `/user/invites/:id` | `RequireAuth` |
| GET | `/user/nutritionist` | `RequireAuth` |
| DELETE | `/user/nutritionist` | `RequireAuth` |
| GET | `/user/chat` | `RequireAuth` — timeline do chat com o nutricionista (mensagens + feedback sobre a IA), em ordem cronológica; `[]` sem vínculo |
| GET | `/user/chat/unread` | `RequireAuth` — `{ hasNutritionist, unreadCount }`: mensagens do nutricionista e feedback não lidos |
| POST | `/user/chat/read` | `RequireAuth` — marca como lidos, numa transação, as mensagens recebidas e o feedback; `404` sem vínculo |
| GET | `/user/chat/stream` | `RequireAuth` — stream SSE (ver "Tempo real (SSE)"); `404` sem vínculo |
| POST | `/user/chat/messages` | `RequireAuth` — `{ text }` envia uma mensagem; `400` vazia ou acima de 2000 caracteres |
| PUT | `/user/chat/messages/:messageId` | `RequireAuth` — `{ text }` edita uma mensagem **própria**; `404` se não é do par ou do paciente |
| DELETE | `/user/chat/messages/:messageId` | `RequireAuth` — exclui (de fato) uma mensagem **própria**; mesma regra do `PUT` |

**Histórico de peso, um registro por dia.** O cadastro (`POST /user` e
`POST /nutritionist/patients`) grava o peso inicial em `UserWeightHistory`
(`source = 1`) na mesma transação da conta. O peso muda por dois caminhos: a
edição do perfil (`PUT /user`, `applyUserUpdate`) e a dialog "Atualizar peso" do
histórico (`PUT /user/weight`, `applyWeightUpdate`, que recebe só `{ weight,
caloriesBurned }`, com a meta já recalculada pelo cliente; `0` mantém a atual).
Os dois travam a linha do usuário (`SELECT ... FOR UPDATE`) e, se o peso
arredondado a uma casa mudou, chamam `saveDailyWeight`: a primeira alteração do
dia (meia-noite de Brasília) cria o registro e as seguintes só o atualizam. Não há
limite de alterações. `GET /user/weight-history` devolve `{ entries }` em ordem
cronológica (teto de 200).

### Meals & Foods (usuário)
| Método | Rota | Middleware |
|---|---|---|
| GET | `/food` | `RequireAuth` |
| GET | `/food/search` | `RequireAuth` |
| GET | `/meal` | `RequireAuth` |
| GET | `/meal/range` | `RequireAuth` |
| POST | `/meal/food` | `RequireAuth` |
| POST | `/meal/food/batch` | `RequireAuth` |
| POST | `/meal/food/batch/new` | `RequireAuth` — alimentos novos (nome + macros) em lote, tudo-ou-nada; reaproveita alimento idêntico já registrado pelo usuário e soma a quantidade. Com `aiDraftId` (da foto ou da descrição), a análise entra no histórico de IA na mesma transação; rascunho inexistente, alheio ou vencido só é ignorado |
| POST | `/meal/food/substitute` | `RequireAuth` — `{ mealId, foodId, substituteId }` troca o alimento da refeição por uma substituição definida pelo nutricionista, numa transação; devolve `{ mealId, replacedFoodId, food }`. `404` se a refeição não é do usuário, o alimento não está nela ou o par não está ligado |
| DELETE | `/meal/food` | `RequireAuth` |

**`GET /food` vs `GET /food/search`.** O primeiro devolve o catálogo inteiro
(ordenado por nome, teto de 500) para a seleção em lote; o segundo é o
autocompletar, exige três caracteres e devolve no máximo cinco. Os dois combinam
alimentos que o usuário já comeu com os prescritos pelo nutricionista, e os dois
**escopam pelo uso real**, não por `created_by` — ver a nota em
[`guidelines-database.md`](guidelines-database.md) §3.2.

A busca (`food-search.go`) ainda **agrupa as porções do mesmo alimento**: o
registro manual, por foto e por texto cria uma linha por porção ("Arroz branco"
150g, 140g...), e sem agrupar elas ocupariam as cinco vagas. Fica uma sugestão por
nome (sem diferenciar maiúsculas e espaços): a prescrita, senão a mais usada,
senão a usada mais recentemente. Nomes que começam com o termo vêm antes dos que
só o contêm.

**`POST /meal/food` e as porções.** Como a busca mostra uma porção por nome, o
usuário escolhe "Arroz branco 150g" e ajusta o peso (o front recalcula os macros
proporcionalmente, em `shared/portion-scaler.ts`). O backend (`saveMealFood`) só
altera um alimento existente no lugar quando o único uso dele é na própria
refeição sendo editada; senão, alterá-lo reescreveria refeições de outros dias ou
a prescrição do nutricionista, e o que foi salvo vira uma nova porção. Uma porção
com o mesmo nome e peso de outra que o usuário já pode usar é reaproveitada, em vez
de duplicada ou recusada (a mesma regra vale para o lote da foto e do texto,
`POST /meal/food/batch/new`). Se a nova porção substitui um item da refeição, a
resposta traz `replacedFoodId`.

### AI
| Método | Rota | Middleware |
|---|---|---|
| POST | `/ai/food/macro` | `RequireAuth` |
| POST | `/ai/food/replace` | `RequireAuth` — a resposta leva `historyId`, o id da linha gravada em `UserAiHistory` |
| POST | `/ai/food/suggestion` | `RequireAuth` |
| POST | `/ai/food/swap` | `RequireAuth` |
| POST | `/ai/food/photo` | `RequireAuth` — multipart, campo `image` (JPEG/PNG/WebP, até 5 MB). Devolve cada alimento do prato separado e um `draftId`. A imagem não é guardada; a análise fica em `UserAiDraft` e só entra no histórico de IA se o paciente salvar a refeição com esse id |
| POST | `/ai/food/text` | `RequireAuth` — JSON `{ "text" }` (até 1000 caracteres), a descrição que o paciente escreveu ou ditou. Extrai os alimentos com `gpt-4.1-mini` e devolve no mesmo formato da foto, com `draftId`; mesma regra de histórico da foto |
| POST | `/ai/food/transcribe` | `RequireAuth` — multipart, campo `audio` (WebM, Ogg, MP4, MP3 ou WAV, até 5 MB). Só transcreve com `gpt-4o-mini-transcribe` e devolve `{ "text" }`, que o front põe no campo da descrição |
| PUT | `/ai/history/:id/choice` | `RequireAuth` — body `{ "itemIndex" }`: o paciente marca qual substituição sugerida clicou. Só na própria interação, só type=2 e só índice que exista na resposta; 204 sem corpo |

### Nutritionist
| Método | Rota | Middleware |
|---|---|---|
| POST | `/nutritionist` | — |
| GET | `/nutritionist/patients` | `RequireNutritionistAuth` |
| POST | `/nutritionist/patients` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id` | `RequireNutritionistAuth` |
| DELETE | `/nutritionist/patients/:id` | `RequireNutritionistAuth` |
| POST | `/nutritionist/invite` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id/foods` | `RequireNutritionistAuth` |
| POST | `/nutritionist/patients/:id/foods` | `RequireNutritionistAuth` — `mealTypes` com ao menos uma refeição (1..4), senão `400` |
| PUT | `/nutritionist/patients/:id/foods/:foodId` | `RequireNutritionistAuth` — mesma regra de `mealTypes` do `POST` |
| DELETE | `/nutritionist/patients/:id/foods/:foodId` | `RequireNutritionistAuth` — apaga junto as substituições do alimento |
| POST | `/nutritionist/patients/:id/foods/:foodId/substitutes` | `RequireNutritionistAuth` — `{ foodIds }` liga alimentos prescritos ao paciente como substituições de `:foodId`, nos dois sentidos; devolve `{ substituteIds }` do alimento como ficaram. `400` para lista vazia, id zero ou o próprio alimento; `404` se algum não está prescrito ao paciente |
| DELETE | `/nutritionist/patients/:id/foods/:foodId/substitutes/:substituteId` | `RequireNutritionistAuth` — desfaz a ligação nos dois sentidos |
| GET | `/nutritionist/foods/search` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id/goals` | `RequireNutritionistAuth` — limites do paciente, com `dailyCalories` calculado; sem nada gravado, tudo `null` e `meals: []` |
| PUT | `/nutritionist/patients/:id/goals` | `RequireNutritionistAuth` — substitui **todos** os limites numa transação e devolve o DTO com `dailyCalories` recalculado (o enviado é ignorado); `400` para macro fora de 1..1000 g, refeição fora de 1..10000 kcal ou tipo de refeição inválido ou repetido |
| GET | `/nutritionist/patients/:id/meal-notes` | `RequireNutritionistAuth` — anotações das refeições do paciente, `[{ mealType, notes }]` |
| PUT | `/nutritionist/patients/:id/meal-notes/:mealType` | `RequireNutritionistAuth` — `{ notes }` grava a anotação de **uma** refeição (1..4); texto vazio a remove. Devolve `{ mealType, notes }` como ficou gravado; `400` para tipo de refeição inválido ou texto acima de 2000 caracteres |
| GET | `/nutritionist/patients/:id/meals` | `RequireNutritionistAuth` — refeições do paciente num dia (`?day=YYYY-MM-DD`), no mesmo formato de `GET /meal`; somente leitura |
| GET | `/nutritionist/patients/:id/meals/range` | `RequireNutritionistAuth` — totais diários do paciente no período (`?from=&to=`, YYYY-MM-DD), no mesmo formato de `GET /meal/range`; tela "Consumo calórico" |
| GET | `/nutritionist/patients/:id/weight-history` | `RequireNutritionistAuth` — histórico de peso do paciente, no mesmo formato de `GET /user/weight-history`; somente leitura |
| GET | `/nutritionist/patients/:id/ai-history` | `RequireNutritionistAuth` |
| POST | `/nutritionist/patients/:id/ai-history/seen` | `RequireNutritionistAuth` — grava `NutritionistPatient.ai_history_seen_at` = agora (a aba Histórico de IA terminou de carregar) e publica no canal do nutricionista |
| GET | `/nutritionist/notifications` | `RequireNutritionistAuth` — badges da lista de pacientes: `[{ patientId, unreadChat, newAiHistory }]`, só pacientes vinculados com algo novo |
| GET | `/nutritionist/patients/:id/notifications` | `RequireNutritionistAuth` — os mesmos contadores de um paciente (zeros quando não há nada); `404` para paciente alheio |
| GET | `/nutritionist/stream` | `RequireNutritionistAuth` — stream SSE do canal do nutricionista (ver "Tempo real (SSE)") |
| PUT | `/nutritionist/patients/:id/ai-history/:historyId/feedback` | `RequireNutritionistAuth` |
| DELETE | `/nutritionist/patients/:id/ai-history/:historyId/feedback` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id/chat` | `RequireNutritionistAuth` — timeline do chat com o paciente, no mesmo formato de `GET /user/chat` |
| GET | `/nutritionist/patients/:id/chat/unread` | `RequireNutritionistAuth` — `{ hasNutritionist: true, unreadCount }`: só mensagens do paciente não lidas (o front usa `GET .../notifications`) |
| POST | `/nutritionist/patients/:id/chat/read` | `RequireNutritionistAuth` — marca como lidas as mensagens do paciente e publica no canal do nutricionista |
| GET | `/nutritionist/patients/:id/chat/stream` | `RequireNutritionistAuth` — stream SSE do par |
| POST | `/nutritionist/patients/:id/chat/messages` | `RequireNutritionistAuth` — `{ text }`, mesmas regras do lado do paciente |
| PUT | `/nutritionist/patients/:id/chat/messages/:messageId` | `RequireNutritionistAuth` — edita uma mensagem **própria** |
| DELETE | `/nutritionist/patients/:id/chat/messages/:messageId` | `RequireNutritionistAuth` — exclui uma mensagem **própria** |

**Limites de calorias e macros do nutricionista.** `GET`/`PUT /nutritionist/patients/:id/goals` e
`GET /user/goals` trocam o mesmo `NutritionGoalsDTO`: `{ dailyCalories, protein,
carbs, fats, meals: [{ mealType, calories }] }`, com `null` (ou refeição ausente)
para valor não definido. O `PUT` sempre recebe o objeto inteiro — `validateNutritionGoals`
confere só os macros (1..1000 g) e as refeições (tipo 1..4, sem repetição, 1..10000 kcal),
e então faz *upsert* em `PatientNutritionGoal` (só macros), apaga as linhas de
`PatientMealCalorieGoal` do paciente e insere as enviadas. O limite de calorias do dia
(`dailyCalories`) é **somente leitura e derivado**: não é gravado nem aceito no `PUT`
(o valor enviado é ignorado); `dailyCaloriesFromMeals` o calcula a cada leitura e na
resposta do `PUT` como a soma dos limites das quatro refeições, e devolve `null` se
alguma refeição não tem limite. Quando existe, tem prioridade sobre
`User.caloriesBurned` na tela; como vem de tabelas à parte, o paciente editar peso ou
perfil não o afeta.
O desvínculo (`unlinkPatient`, chamado por `DELETE /user/nutritionist` e
`DELETE /nutritionist/patients/:id`) apaga os limites do par na mesma transação; por
isso `GET /user/goals` não precisa conferir o vínculo.

**Anotações das refeições.** Texto livre do nutricionista sobre como o paciente deve
montar cada refeição ("100g de proteína; 60g de arroz ou macarrão"), em
`PatientMealNote`, no máximo uma por refeição e independente do limite de calorias.
Ao contrário de `/goals`, o `PUT` é **por refeição** (`/meal-notes/:mealType`):
`normalizeMealNote` tira os espaços das pontas e limita a 2000 caracteres (contados
em runas, não bytes); texto vazio apaga a linha, senão faz *upsert*. Quebras de linha
são mantidas e o front mostra o texto como está, sem HTML. O desvínculo também apaga
as anotações do par (`deleteMealNotes`, na mesma transação), então
`GET /user/meal-notes` não confere o vínculo.

**Substituições entre alimentos.** O nutricionista liga alimentos que prescreveu ao paciente
como substituíveis entre si (carne ↔ peixe), em `PatientFoodSubstitution`. A ligação é de mão
dupla e é **gravada nos dois sentidos** numa transação (`addFoodSubstitutes`), então ler as de
um alimento é só filtrar por `food_id`; a remoção apaga os dois sentidos num statement só. Vale
**só para aquele paciente**: o mesmo `UserFood` pode estar prescrito a outro, e a chave tem
`patient_id`. `allPrescribed` recusa com `404` qualquer id fora de `NutritionistPatientFood`
daquele par. `GET .../foods` devolve em cada alimento `substituteIds` (omitido quando vazio,
`attachSubstituteIDs`), e o front mapeia os ids para os alimentos da própria lista. Tirar a
prescrição (`DeletePatientFoodHandler`) apaga as ligações do alimento na mesma transação da
ponte, porque o `UserFood` pode sobreviver e a cascata da FK não dispararia; o desvínculo apaga
todas as do par (`deletePatientFoodSubstitutions`). Do lado do paciente, `GET
/user/food-substitutes` filtra os dois lados pelos prescritos, e `POST /meal/food/substitute`
(`substituteMealFood`) troca numa transação: trava a linha do alimento em `MealFood`, confere a
ligação, apaga o alimento e grava o substituto com as mesmas porções — somando, até 999, se ele
já estava na refeição.

**Chat entre nutricionista e paciente.** Mensagens livres em `ChatMessage`, uma linha por
mensagem, com o par (`nutritionist_id`, `patient_id`) e o `sender` (1=paciente,
2=nutricionista). O par **nunca vem do corpo nem da query string**: do lado do paciente sai da
sessão e de `findUserNutritionist`; do nutricionista, do `:id` da rota validado por
`verifyPatientOwnership` (paciente alheio → `404`). A timeline (`listChatTimeline`) é montada no
servidor e igual para os dois lados: junta as até 500 mensagens mais recentes do par com o
feedback sobre a IA que o nutricionista deu (`listFeedbackEntries`, teto de 200), cada feedback
posicionado pela data da **última edição** (`updated_at`), e ordena tudo cronologicamente. Cada
item (`ChatItem`) tem `kind` (`message` ou `feedback`), `sender`, `text`, `edited` (quando
`updated_at > created_at`), `entry` (a interação com a IA, só no feedback) e `unread`, relativo
a quem vê. Não há paginação, anexos nem resposta a uma mensagem específica. `normalizeChatText`
tira os espaços das pontas, recusa texto vazio e limita a 2000 caracteres (em runas). Editar e
excluir passam por `ownMessageScope`, que exige id, par **e** `sender` de quem pede: qualquer
outra combinação responde `404`, sem revelar se o id existe; a exclusão é física. `read_at`
fica na própria linha (cada mensagem tem um só destinatário) e só alimenta o badge de quem
recebe — **não há recibo de leitura**: `POST .../chat/read` não publica nada na conversa (do
lado do nutricionista, só no canal dele, para outras abas tirarem o badge).
No paciente, a contagem e a marcação de leitura somam o feedback sobre a IA não lido
(`countPatientUnreadFeedback`, `markPatientFeedbackReadOn`, na mesma transação). O desvínculo
**não** apaga as mensagens (ao contrário do feedback, apagado em `unlinkPatient`): elas ficam
inacessíveis porque toda rota do chat exige o vínculo ativo, e reaparecem se o mesmo par voltar
a se vincular.

**Notificações do nutricionista.** `nutritionist-notification-handler.go` conta, por paciente, o
que há de novo (`loadPatientNotifications`, duas consultas agrupadas por paciente, a cada
pedido): `unreadChat`, as mensagens do paciente ainda sem `read_at`, e `newAiHistory`, as
interações em `UserAiHistory` criadas depois de `NutritionistPatient.ai_history_seen_at` (`NULL`
= nunca abriu a aba, então todo o histórico conta). Só entram os tipos que a aba Histórico de IA
mostra (`listedAiHistoryTypes`: sugestão, substituição e equivalência calórica), para o número
nunca ser maior que o que a aba explica. As duas contagens fazem *join* com o vínculo ativo:
mensagens de ex-pacientes, que ficam no banco, não contam. `ai_history_seen_at` é gravado por
`POST .../ai-history/seen`, que o front chama **depois** de mostrar a lista; como fica no
vínculo, some com ele e volta a `NULL` num novo vínculo.

### Nutritionist — Consultations
| Método | Rota | Middleware |
|---|---|---|
| GET | `/nutritionist/patients/:id/consultations` | `RequireNutritionistAuth` |
| POST | `/nutritionist/patients/:id/consultations` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id/consultations/:consultationId` | `RequireNutritionistAuth` |
| PUT | `/nutritionist/patients/:id/consultations/:consultationId` | `RequireNutritionistAuth` |
| POST | `/nutritionist/patients/:id/consultations/:consultationId/finalize` | `RequireNutritionistAuth` |
| GET | `/nutritionist/patients/:id/consultation-summary` | `RequireNutritionistAuth` |

**Convenção:** sempre que adicionar uma rota, definir explicitamente o middleware. **Não existem rotas autenticadas sem middleware.**

**Autorização de sub-recurso.** Verificar o dono do paciente não basta quando a rota
carrega o id de um filho. `authorizeFeedbackWrite` checa as duas coisas — o paciente é
deste nutricionista **e** a interação é daquele paciente — porque só a primeira deixaria
um `:historyId` forjado alcançar o histórico de um paciente alheio. Ela devolve o par
(`chat.PairKey`) já validado, que o upsert e a remoção do feedback usam para gravar e para
publicar no hub do chat (o feedback aparece na conversa). `loadConsultation` segue o mesmo
princípio, escopando o `WHERE` nos três ids; no chat, `ownMessageScope` escopa par, id e autor.

### Tempo real (SSE)

O chat e os badges do nutricionista atualizam ao vivo por **Server-Sent Events**, em dois
tipos de canal, servidos pelo mesmo `streamEvents` (antes `streamChat`):

- **Conversa** (`PairKey` do par): `GET /user/chat/stream` e
  `GET /nutritionist/patients/:id/chat/stream`, um stream por tela de chat aberta.
- **Canal do nutricionista** (`chat.InboxKey(nutritionistID)`, um `PairKey` com `PatientID` 0,
  que nunca colide com uma conversa porque ids de usuário começam em 1): `GET /nutritionist/stream`,
  assinado pela lista de pacientes e pela ficha do paciente, que recarregam os contadores a cada
  abertura do stream e a cada aviso.

A home do paciente não tem stream: o ponto do chat é calculado na carga.

- **Hub em memória** (`chat/hub.go`): pub/sub por par (`PairKey`). Cada stream assina com um
  canal de capacidade 1; `Publish` nunca bloqueia e avisos seguidos se fundem num só; o
  `unsubscribe` é idempotente e roda quando a conexão termina. Na **conversa** publicam: criar,
  editar e excluir mensagem, gravar ou apagar feedback sobre a IA e o desvínculo; marcar como lido
  **não** publica nela. No **canal do nutricionista** publicam: o paciente gravar uma interação
  com a IA (`saveAIHistory` → `notifyPatientActivity`, que acha o nutricionista pelo vínculo e
  ignora falhas), o paciente criar, editar ou excluir mensagem (`publishChatChange`) e o próprio
  nutricionista marcar o chat como lido ou o histórico de IA como visto (para outras abas abertas
  dele tirarem o badge).
- **Protocolo:** `event: changed` sem dados — o cliente recarrega a timeline inteira (o mesmo
  caminho cobre criação, edição, exclusão e feedback). A cada 25 s vai um comentário `: ping`,
  que mantém a conexão viva em proxies e faz o servidor notar cedo um cliente que sumiu.
- **Headers:** `Content-Type: text/event-stream`, `Cache-Control: no-cache` e
  `X-Accel-Buffering: no` (sem ele um nginx na frente acumula a resposta e nada chega). Os
  headers são enviados (`Flush`) logo ao abrir, porque o `EventSource` só dispara `open` quando
  eles chegam.
- **Fim da conexão:** pelo contexto da requisição, que o `net/http` cancela quando o cliente
  desconecta. Não usa `ctx.Stream` do Gin (depende do `CloseNotifier`, deprecated). Nenhuma
  conexão de banco fica presa: a autorização termina antes do loop.
- **Cuidado:** depende de o servidor **não ter `WriteTimeout`** (`router.Run` não define um).
  Se um timeout de escrita for configurado — no Go ou num proxy —, toda conexão SSE cai ao
  atingir o prazo; o cliente reconecta, mas fica em ciclo.
- **Escala:** o hub vive no processo. Com mais de uma instância da API, uma mensagem gravada
  numa não avisaria quem está conectado na outra; aí o hub vira Redis pub/sub, sem mudar quem
  publica ou assina.
- **Cliente:** `shared/chat/chat-stream.ts` embrulha o `EventSource` num `Observable`. O
  navegador reconecta sozinho em queda de rede e 5xx, mas desiste em 401/404; nesse caso o
  front reconecta com espera de 2, 5, 10 e 30 s. Todo `open` (inclusive a reconexão) recarrega
  a timeline, para recuperar o que passou com a conexão caída.
- **Testes:** `chat/hub_test.go` (sem banco: entrega só ao mesmo par, fusão de avisos sem
  bloquear, `unsubscribe` tirando a conexão e o par vazio) e `handler/chat-handler_test.go` (MySQL: normalização do texto, ordem da
  timeline, escopo do par e `404` para outro nutricionista, não lidas por lado, edição e
  exclusão só pelo autor, mensagens preservadas no desvínculo e o stream entregando `changed` e
  saindo do hub ao desconectar). `handler/nutritionist-notification-handler_test.go` (MySQL):
  contadores, histórico visto, tipo não listado ignorado, escopo do vínculo e desvínculo, e
  `saveAIHistory` avisando o canal do nutricionista.

---

## 6. Autenticação

- Login retorna um JWT assinado com `JWT_SECRET` (HS256), claims `sub`, `exp` e `role`.
- O token vai num cookie **`Authorization`** marcado como **HTTP-only** e **Secure** (em produção).
- O frontend nunca lê o cookie; o navegador o envia automaticamente pelo `withCredentials`.
- Expiração validada manualmente no middleware contra `services.GetCurrentTime()`.
- Logout limpa o cookie no client (response).

**Por que cookie HTTP-only?** Mitiga XSS — o token nunca fica acessível ao JavaScript do frontend.

---

## 7. CORS

Configurado em `router/router.go` com:
- `AllowOrigins` lido de `FRONTEND_ORIGIN` (env). Exemplo: `https://app.seudominio.com`.
- `AllowCredentials: true` — obrigatório para o cookie ser aceito pelo browser.
- Métodos permitidos: `GET`, `POST`, `PUT`, `DELETE`, `OPTIONS`.

**Cuidado:** com `AllowCredentials: true`, `AllowOrigins` **NÃO pode** ser `*`. Sempre uma origem específica.

---

## 8. Variáveis de Ambiente

Definidas em `api/.env`. Obrigatórias:

| Variável | Descrição |
|---|---|
| `DB_USER` | Usuário MySQL |
| `DB_PASS` | Senha MySQL |
| `DB_HOST` | Host MySQL (`localhost` ou IP) |
| `DB_PORT` | Porta MySQL (`3306` no docker-compose) |
| `DB_NAME` | Nome do schema (`nutritiouz`) |
| `JWT_SECRET` | Segredo HMAC para assinatura do JWT |
| `FRONTEND_ORIGIN` | Origin permitida no CORS |
| `OPENAI_KEY` | Chave da API OpenAI (o nome é este, não `OPENAI_API_KEY`) |
| `PORT` | (opcional) porta HTTP — default `8080` |

**NUNCA** commitar o `.env`. Manter um `.env.example` (sem segredos) atualizado é prática esperada.

---

## 9. Tratamento de Erros

- Validators retornam `ErrorReturn` (`validators/errorReturn.go`) com mensagens estruturadas.
- Handlers respondem via helpers em `handler/response.go` (códigos HTTP semânticos: 400, 401, 403, 404, 409, 500).
- Erros internos são logados via `config.GetLogger(...)`; o cliente recebe mensagem genérica para evitar vazamento de detalhes.

---

## 10. Convenções Go

- `gofmt` obrigatório. Sem exceções.
- Nomes idiomáticos: `CamelCase` para exportados, `camelCase` para internos.
- Erros sempre tratados — `_ = err` apenas com comentário explicativo.
- Funções públicas devem ter um comentário começando com o nome da função (padrão godoc) **quando** a função for parte de uma API consumida por outro pacote.
- Pacotes pequenos e focados. Se `handler/` crescer demais, agrupe por feature em subpacotes.
- Testes em `*_test.go` ao lado do arquivo testado; usar `go test ./...`.

---

## 11. Adicionando uma Nova Feature

Roteiro recomendado:

1. **Schema** — definir/alterar struct GORM em `schemas/` e adicionar/atualizar tabela em `db/tables.sql`. Registrar o nome em `db/tables.go`.
2. **Validator** — criar `validators/<feature>-validator.go` se a entrada for não trivial.
3. **Handler** — criar `handler/<feature>-handler.go` com as funções HTTP.
4. **Rota** — registrar em `router/routes.go` com o middleware adequado.
5. **Teste** — adicionar `*_test.go` cobrindo o caminho feliz e os erros principais.
6. **DTO de resposta** — se o modelo expõe campos sensíveis, criar `*Response` e método `ToResponse()`.

---

## 12. Build e Execução Local

```bash
# Subir o MySQL local
docker-compose up -d

# Rodar o servidor em modo dev
cd api
go run main.go

# Build de release
go build -o Nutritiouz.exe .

# Testes
go test ./...
```

Servidor escuta em `0.0.0.0:8080` por padrão.
