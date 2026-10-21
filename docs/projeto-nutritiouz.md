# Nutritiouz — Documento de Referência do Projeto (TCC)

> Documento consolidado que reúne a parte conceitual do TCC (originada dos arquivos `.md`
> em `docs/`) e a liga à implementação real do código. Serve como **fonte de verdade do
> domínio** para escrever a monografia e para entender como o sistema funciona.
>
> Fontes primárias: [`Objetivo.md`](Objetivo.md),
> [`Pesquisa de mercado de Apps para nutricionistas.md`](Pesquisa%20de%20mercado%20de%20Apps%20para%20nutricionistas.md),
> [`TCC - App Nutricional - Notes.md`](TCC%20-%20App%20Nutricional%20-%20Notes.md),
> [`pesquisa-mercado-concorrentes-2026.md`](pesquisa-mercado-concorrentes-2026.md) (levantamento
> de concorrentes de out/2026).
> Documentação técnica: [`backend-architecture.md`](backend-architecture.md),
> [`guidelines-frontend.md`](guidelines-frontend.md),
> [`guidelines-database.md`](guidelines-database.md),
> [`arquitetura-alvo.md`](arquitetura-alvo.md) (análise do MVP e arquitetura alvo Web + mobile).

---

## 1. Visão geral

**Título do trabalho:** *Desenvolvimento de um Aplicativo Inteligente para Apoio Nutricional
com Sugestões de Substituições Calóricas feitas por IA e Acompanhamento de Progresso Corporal.*

**Tema:** Aplicativo de acompanhamento nutricional com sugestões de substituição equivalentes
por IA e monitoramento de progresso.

**Objetivo:** ajudar o usuário a manter o equilíbrio calórico da dieta com sugestões de
substituições alimentares, cálculo automático do consumo diário e acompanhamento de progresso
focado em **manter, ganhar ou perder peso** — e, ao mesmo tempo, oferecer ao **nutricionista**
ferramentas que otimizam o acompanhamento remoto dos pacientes.

**Diferencial central:** integração simultânea de **nutricionista + Inteligência Artificial**
numa só plataforma. É o que separa o Nutritiouz dos apps de contagem calórica tradicionais.

> **Natureza do trabalho:** o sistema desenvolvido em **Go + Angular é um MVP** (protótipo
> funcional) usado para **apresentar/demonstrar** o projeto. O **TCC será escrito em formato de
> artigo** (não monografia longa) — texto enxuto e objetivo, com a estrutura típica de artigo
> acadêmico.

O sistema tem **dois públicos com trilhas de uso separadas**:

- **Usuário/paciente** — registra refeições (manualmente, por foto, por texto ou por voz),
  recebe ajuda da IA (substituições, sugestões, equivalência calórica) e acompanha sua
  evolução. Plataforma-alvo: aplicativo **Android/iOS em Angular + Capacitor** (proposto);
  hoje, SPA web responsiva.
- **Nutricionista** — convida ou cadastra pacientes, prescreve alimentos, acompanha o diário e
  o uso de IA do paciente, registra consultas e recebe resumos gerados por IA.
  Plataforma-alvo: **web**.

---

## 2. Problema e justificativa

A crescente preocupação com saúde e alimentação impulsionou diversas tecnologias de
acompanhamento nutricional. Porém, os aplicativos existentes apresentam limitações recorrentes:

- **Falta de personalização** e dificuldade de uso por parte de usuários leigos.
- **Ausência de integração com profissionais** (nutricionistas), o que limita a eficácia no
  acompanhamento contínuo das dietas.
- **UI/UX deficiente** — interfaces confusas que tornam o uso cansativo, um dos principais
  pontos fracos dos apps de contagem calórica atuais.
- **Baixa adesão e baixo vínculo** — consultas com nutricionistas muitas vezes não criam
  vínculo, o que reduz o engajamento de longo prazo e a fidelização do paciente.

Diante disso, surge a necessidade de uma solução que una **praticidade, personalização e
suporte profissional**, com interface intuitiva e recursos inteligentes. O uso de IA para
interpretar registros alimentares e sugerir substituições saudáveis, aliado ao acompanhamento
remoto por nutricionistas, representa um avanço no suporte à **adesão e manutenção de dietas**.

A proposta atende tanto ao público que tem dificuldade em seguir uma rotina alimentar saudável
quanto aos nutricionistas que querem acompanhar seus pacientes de forma mais prática.

---

## 3. Pesquisa de mercado (referencial)

Foram analisados aplicativos voltados a nutricionistas, contadores de calorias com IA e
entrantes brasileiros (levantamento completo, com 25 apps e fontes, em
[`pesquisa-mercado-concorrentes-2026.md`](pesquisa-mercado-concorrentes-2026.md)). O
ponto-chave se mantém em 2026: **os softwares mais usados por nutricionistas no Brasil colocam a
IA no consultório, e os apps de IA para o consumidor não conhecem o nutricionista do paciente**.
Nenhum combina, de forma nativa, vínculo com o próprio nutricionista + IA voltada ao paciente
da forma proposta aqui.

| App | Foco | Integração nutri-paciente | Uso de IA |
|---|---|---|---|
| **DietBox** | Mais usado por nutricionistas no Brasil; gestão completa | Forte: prescrição, agenda, videoconferência, chat, diário com foto ou texto, gestão financeira | **Só para o nutricionista**: assistente de plano alimentar, medidas corporais por foto (DB360), suporte |
| **WebDiet** | Plataforma para nutricionistas | Prescrição, exames, diário com fotos e comentários, chat no app | IA **orienta o nutricionista** (exames, anamnese) e gera imagens do plano |
| **Nutrio** | Plataforma para nutricionistas | Prescrição, exames, consultas online, diário com fotos; grátis sem IA, R$ 44,90/mês com IA | IA **orienta o nutricionista**: monta o plano com macros e substituições, anamnese por voz, lê exames em PDF |
| **MyFitnessPal / Cal AI** | Contagem calórica para o usuário final; comprou o Cal AI em 2026 (15 mi downloads) | Sem nutricionista como recurso nativo | Registro por **foto e voz** no plano Premium+ (US$ 24,99/mês); sem substituição ligada a uma prescrição |
| **Fitia, Lifesum, Welling, Noom** | Contadores de calorias com IA (exterior) | Sem nutricionista; o Welling aceita anotações de um profissional externo | Registro por foto, voz e texto; coach conversacional; planos gerados por IA |
| **Fitlab** (BR) | IA + nutricionistas parceiros | Rede fechada de profissionais; a IA incorpora a metodologia de cada um | Plano gerado por IA; feedback sobre refeições entre consultas. **Concorrente mais próximo** |
| **CalorIA, Pratoscópio, FitSnap AI** (BR) | Foto → calorias para o consumidor | Sem nutricionista (o CalorIA importa a dieta em PDF) | Reconhecimento de refeição por foto, texto e áudio; CalorIA no WhatsApp por R$ 19,99/mês |
| **Nutritiouz** (proposta) | Paciente + seu próprio nutricionista | Nativa: convite de paciente, limites e substituições prescritos por refeição, chat, histórico de uso de IA do paciente visível e comentável pelo nutri | **IA voltada ao paciente** (foto, texto e voz com revisão antes de gravar; substituições, sugestões, equivalência calórica, macros) + **resumo de consulta por IA** para o nutri |

**Funcionalidades essenciais ao nutricionista (segundo a pesquisa):** prescrição alimentar,
acompanhamento, envio/solicitação de exames, anamnese e **resumo da consulta por IA** (a
consulta é registrada e a IA descreve os pontos mais importantes para a atenção do
nutricionista).

**Observações relevantes da pesquisa:**

- Nos softwares brasileiros, a foto do paciente no diário é **registro passivo**, revisado por um
  humano; nenhum a converte em alimentos e macros. O Nutritiouz faz essa conversão e ainda deixa
  o paciente revisar o resultado antes de gravar.
- Reconhecimento por foto virou padrão no B2C, mas com precisão limitada (estudo citado pela
  RaftLabs achou subestimação média de 345 kcal por refeição no Cal AI). Isso reforça a
  supervisão do nutricionista como diferencial, não como fricção.
- O modelo **freemium para o nutricionista** (Nutrio sem IA, Nutronum até 5 pacientes, MyNetDiary
  Professional Connect grátis) é tendência e compatível com a proposta de negócio da seção 4.
- Fraquezas do Nutritiouz frente aos líderes: sem gestão de consultório (agenda, financeiro,
  exames), sem base alimentar oficial (TACO) e ainda web (Capacitor é proposta).

---

## 4. Público-alvo

- Pessoas em acompanhamento nutricional.
- Atletas e praticantes de academia.
- Pessoas com dificuldade em seguir dietas restritivas.
- Nutricionistas que precisam acompanhar pacientes remotamente.

**Modelo de negócio (proposto):** acesso gratuito com AdSense; limites de uso de
funcionalidades conforme o plano (por exemplo, quantidade de perguntas à IA). O **nutricionista
não paga** para usar — ao indicar o app aos pacientes, ele contribui com a divulgação e amplia
a base de usuários. No modelo, o nutricionista usa apenas a versão **web** para prescrever
dietas e acompanhar pacientes.

---

## 5. Funcionalidades (proposta × implementação)

Tabela de funcionalidades do projeto, com o **status real no código**. Legenda:
✅ Implementado · 🟡 Parcial · 🔭 Futuro/proposto.

| Categoria | Funcionalidade | Descrição | Status | Onde no código |
|---|---|---|---|---|
| Controle Nutricional | Registro alimentar diário (manual) | Usuário informa alimento, peso e macros; ao mudar o peso de uma porção já usada, os macros são recalculados proporcionalmente | ✅ | `POST /meal/food`, `GET /meal`; `UserDayComponent`, `UserMealFormComponent`, `PortionScaler` |
| Controle Nutricional | Seleção em lote de alimentos já usados | Marcar vários alimentos do catálogo (próprios e prescritos) e registrá-los de uma vez; os que o nutricionista marcou para aquela refeição aparecem primeiro | ✅ | `GET /food`, `POST /meal/food/batch`; `FoodPickerDialogComponent` |
| Controle Nutricional | Registro alimentar por **foto** do prato | Câmera ou galeria; a IA separa os alimentos do prato com peso e macros estimados | ✅ | `POST /ai/food/photo` (`FoodPhotoHandler`); FAB de IA em `UserDayComponent` |
| Controle Nutricional | Registro alimentar por **texto** e **voz** (PLN) | Descrever ou ditar a refeição em linguagem natural; a IA transcreve o áudio e extrai os alimentos | ✅ | `POST /ai/food/transcribe`, `POST /ai/food/text`; `FoodTextDialogComponent`, `AudioRecorderService` |
| Controle Nutricional | Revisão do que a IA identificou | Antes de gravar, o usuário escolhe a refeição, ajusta ou remove itens e salva tudo de uma vez | ✅ | `POST /meal/food/batch/new`; `FoodBatchResultDialogComponent` |
| Controle Nutricional | Cálculo de macros do alimento por IA | Obter calorias/proteínas/carbo/gordura de um alimento e peso | ✅ | `POST /ai/food/macro` (`GetFoodMacroHandler`); `ai.service.fetchNutrients` |
| Sugestões Inteligentes | **Substituição** de alimento por IA | Buscar 3 alternativas equivalentes para trocar um alimento (com motivo opcional) | ✅ | `POST /ai/food/replace` (`ReplaceFoodHandler`); `food-replace-dialog` |
| Sugestões Inteligentes | **Sugestão** do melhor alimento por IA | Entre 2–10 candidatos, a IA escolhe o melhor para a meta do usuário | ✅ | `POST /ai/food/suggestion` (`SuggestFoodHandler`); `food-candidates-dialog` |
| Sugestões Inteligentes | **Equivalência calórica** por IA | Calcular o peso de um alimento-alvo com calorias equivalentes às do alimento de origem | ✅ | `POST /ai/food/swap` (`CalorieEquivHandler`); `food-calorie-swap-dialog` |
| Sugestões Inteligentes | **Receitas inteligentes** por IA | Receitas baseadas em meta calórica, restrições e preferências | 🔭 | — (proposto) |
| Análise e Progresso | Gráficos de calorias e progresso | Acompanhamento semanal/mensal com base em registro e pesagens | 🟡 | `GET /meal/range` (`ListMealRangeHandler`); `UserDashboardComponent` (7/30 dias, Chart.js). Composição corporal/pesagens contínuas: parcial |
| Integração com Nutricionista | Perfil profissional do nutri | Conta específica para lançar dietas e acompanhar pacientes | ✅ | `POST /nutritionist`, login próprio; rotas `/nutritionist/*` |
| Integração com Nutricionista | Convite de paciente | Nutri convida usuário por e-mail; usuário aceita/recusa | ✅ | `POST /nutritionist/invite`, `GET /user/invites`, `PUT /user/invites/:id` |
| Integração com Nutricionista | Cadastro de paciente pelo nutri | Nutri cria a conta de quem ainda não usa o app, já vinculada a ele | ✅ | `POST /nutritionist/patients` (`CreatePatientHandler`) |
| Integração com Nutricionista | Prescrição de alimentos ao paciente | Nutri cria/edita biblioteca de alimentos do paciente (com estimativa de macros por IA e recálculo pelo peso) e marca em quais refeições cada um se encaixa; os alimentos ficam numa tela própria, aberta pela aba Refeições, com as tags e filtro por refeição | ✅ | `.../patients/:id/foods` (CRUD); `PatientFoodsComponent` (`/nutritionist/patients/:id/foods`); tabela `FoodMealType` |
| Integração com Nutricionista | Limites de calorias e macros do paciente | Nutri define os valores diários de macros e o limite de calorias de cada refeição; com as quatro refeições preenchidas, a soma vira o limite de calorias do dia (calculado no backend). O paciente os vê no diário e no dashboard (só o que foi definido) | ✅ | `GET/PUT /nutritionist/patients/:id/goals`, `GET /user/goals`; `PatientMealsTabComponent`, `CalorieGoalDialogComponent`; tabelas `PatientNutritionGoal`, `PatientMealCalorieGoal` |
| Integração com Nutricionista | Substituições entre alimentos do paciente | Nutri liga, na tela de alimentos do paciente, alimentos prescritos que se substituem (carne ↔ peixe), pela mesma lista da seleção em lote do paciente; a ligação é de mão dupla e vale só para aquele paciente. O paciente troca o alimento na refeição pelo botão de substituir no cartão, mantendo as porções | ✅ | `POST/DELETE .../foods/:foodId/substitutes`, `GET /user/food-substitutes`, `POST /meal/food/substitute`; `FoodSubstitutesDialogComponent`, `FoodSubstituteDialogComponent`, `FoodSelectListComponent`; tabela `PatientFoodSubstitution` |
| Integração com Nutricionista | Anotações das refeições | Nutri escreve, em cada cartão da aba Refeições, como o paciente deve montar a refeição (ex.: "100g de proteína; 60g de arroz ou macarrão"). O paciente vê um ícone no cartão daquela refeição no diário e abre o texto só para leitura | ✅ | `GET /nutritionist/patients/:id/meal-notes`, `PUT .../meal-notes/:mealType`, `GET /user/meal-notes`; `MealNoteDialogComponent`, `MealNoteViewDialogComponent`; tabela `PatientMealNote` |
| Integração com Nutricionista | Histórico de refeições do paciente | Nutri navega, em modo leitura, pelo diário do paciente dia a dia | ✅ | `GET /nutritionist/patients/:id/meals`; `PatientMealHistoryComponent` |
| Integração com Nutricionista | **Registro de consulta + resumo por IA** | Nutri registra a consulta; ao finalizar, a IA gera um resumo | ✅ | `.../consultations` (CRUD) + `.../finalize`; `ConsultationDetail/HistoryComponent` |
| Integração com Nutricionista | **Histórico de uso de IA do paciente** | Nutri vê as interações de IA feitas pelo paciente (substituição, sugestão e equivalência; foto, texto e voz não entram) | ✅ | `GET /nutritionist/patients/:id/ai-history`; `AiHistoryTabComponent` |
| Integração com Nutricionista | **Feedback do nutri sobre a IA** | Nutri concorda/discorda e comenta cada interação; o paciente recebe o retorno no chat, com indicador de não lido | ✅ | `PUT/DELETE .../ai-history/:historyId/feedback`, `GET /user/chat`; `ChatThreadComponent` |
| Integração com Nutricionista | **Chat nutri ↔ paciente** | Conversa de texto entre os dois do vínculo, em tempo real (SSE), com o feedback sobre a IA como item da conversa; cada lado edita e exclui só as próprias mensagens; badge de não lidas dos dois lados, sem recibo de leitura. Sem anexos nem *push* | ✅ | `/user/chat*`, `/nutritionist/patients/:id/chat*`; `NutritionistChatComponent`, `PatientChatComponent`, `shared/chat/`; tabela `ChatMessage` |
| Gamificação | Recompensas e compartilhamento | Recompensas visuais ao bater metas; compartilhar progresso | 🔭 | — (proposto) |
| Segurança | Reportar sugestão de IA ao nutri/sistema | Usuário reporta uma resposta da IA em que não confia | 🔭 | — (proposto); hoje há disclaimer de IA nos diálogos de resultado |

> **Regra ao escrever o TCC:** ao descrever uma funcionalidade, deixe explícito se ela está
> **implementada** ou é **proposta/futura**. Não afirme como pronto o que está marcado 🔭/🟡.

---

## 6. Uso de Inteligência Artificial

A IA é fornecida por um cliente OpenAI no backend (camada `api/ai/`), com prompts que sempre
exigem **saída em JSON** e injetam o **contexto do usuário** (idade calculada da data de
nascimento, peso, altura, gênero, nível de atividade, meta, alergias/restrições e país) para
gerar respostas personalizadas e culturalmente compatíveis. Há lógica de *retry* com backoff e
temperatura baixa (respostas mais determinísticas).

**Operações de IA do lado do paciente** (todas exigem autenticação e são registradas em
`UserAiHistory`, exceto a consulta de macros):

1. **Macros do alimento** — `POST /ai/food/macro`. Dado nome + peso, retorna
   calorias/proteínas/carbos/gorduras (base TACO/USDA).
2. **Substituição** — `POST /ai/food/replace`. Retorna **exatamente 3** substituições com peso
   equivalente, respeitando alergias e tipo de dieta, mantendo equivalência calórica dentro de
   tolerância, com explicação. *(salva no histórico — tipo 2)*
3. **Sugestão** — `POST /ai/food/suggestion`. Entre 2–10 candidatos, escolhe o melhor para a
   meta do usuário, com justificativa. *(salva no histórico — tipo 1)*
4. **Equivalência calórica** — `POST /ai/food/swap`. Calcula o peso do alimento-alvo com
   calorias equivalentes às do alimento de origem. *(salva no histórico — tipo 3)*

**Operação de IA do lado do nutricionista:**

5. **Resumo de consulta** — ao finalizar a consulta
   (`POST /nutritionist/patients/:id/consultations/:consultationId/finalize`), a IA gera um
   resumo objetivo (~6 frases) a partir de título, anotações, observações, próximos passos,
   peso, medidas e data — **encadeando o resumo da consulta anterior** para descrever a
   evolução do paciente (mudança de peso, adesão). O resultado é gravado em `Consultation.AISummary`.

**Registro alimentar por foto, texto e voz (implementado):** três modos em que a IA propõe os
alimentos e o paciente confirma. Ao contrário das operações 2 a 4, **não** usam o perfil do
usuário como contexto e **não** são gravados em `UserAiHistory`.

6. **Foto do prato** — `POST /ai/food/photo`. A imagem (reduzida no cliente a 1 024 px) vai ao
   `gpt-4.1-mini` com visão, que separa até 10 alimentos com peso e macros estimados (base
   TACO/USDA). Tempo limite de 45 s.
7. **Descrição em linguagem natural** — `POST /ai/food/text`. O paciente escreve, por exemplo,
   “almocei arroz, feijão e um filé de frango”, e a IA extrai os alimentos no mesmo formato da
   foto. É a realização do **PLN** previsto na proposta original.
8. **Ditado** — `POST /ai/food/transcribe`. O áudio (até 60 s) é transcrito pelo
   `gpt-4o-mini-transcribe` e o texto entra no campo da descrição, onde pode ser corrigido
   antes de seguir para a operação 7.

Os três terminam na mesma **revisão**: o paciente escolhe a refeição, ajusta ou remove itens e
só então grava (`POST /meal/food/batch/new`). A foto e o áudio não são armazenados.

**Confiabilidade:** os diálogos de resultado da IA exibem um *disclaimer* sobre a precisão das
respostas; o histórico das operações 2 a 4 fica disponível ao nutricionista, que pode avaliá-las
e comentá-las, e esse retorno chega ao paciente. As operações 6 a 8 ficam fora desse ciclo de
supervisão: o nutricionista vê os alimentos confirmados no diário, não a proposta da IA.

---

## 7. Arquitetura técnica (resumo)

Monorepo com dois runtimes independentes (ver detalhes nos docs técnicos):

- **Frontend** — Angular 21 (componentes *standalone*, sem NgModules), Angular Material +
  Tailwind, locale `pt-BR`. Estado global em `app-context.ts` (sessão) e `user-meal.store.ts`
  (refeições do dia, com totais via *signals*). Detalhes: [`guidelines-frontend.md`](guidelines-frontend.md).
- **Backend** — Go 1.23 com Gin + GORM + MySQL; camada `ai/` para OpenAI. Rotas sob `/api`.
  Detalhes: [`backend-architecture.md`](backend-architecture.md).
- **Banco** — MySQL 8 (via `docker-compose`). Detalhes e diagrama ER:
  [`guidelines-database.md`](guidelines-database.md).

**Autenticação e papéis:** JWT armazenado em **cookie HttpOnly** (`Authorization`). Dois papéis
distintos (`user` / `nutritionist`) com middlewares e árvores de rotas separadas. O frontend
envia o cookie automaticamente (`withCredentials`), sem header `Authorization`. Guards no
Angular separam as áreas de usuário e de nutricionista.

**Arquitetura alvo (proposta):** a evolução para Web (nutricionista) + aplicativo iOS/Android
(paciente, Angular + Capacitor) sobre AWS, com os requisitos que ela introduz e as alternativas
descartadas, está em [`arquitetura-alvo.md`](arquitetura-alvo.md). Nada dali está implementado.

**Decisão de stack do app (para a defesa):** Angular + Capacitor foi escolhido por método, não
por reaproveitamento de código (seção 14.1 de `arquitetura-alvo.md`):

1. **Filtros eliminatórios:** PWA cai por não ter push confiável no iOS nem Keychain; Flutter
   como cliente único cai porque o Web em *canvas* não cumpre o orçamento de bundle do Web.
2. **Matriz ponderada** entre Capacitor, React Native, Flutter, Kotlin Multiplatform e nativo:
   Capacitor 4,30; React Native 3,80; Flutter 3,50. O critério dominante é a consistência
   dos dados de saúde entre nutricionista e paciente (`UserMealStore` e os cartões de alimento
   já são os mesmos nos dois perfis).
3. **Análise de sensibilidade:** a escolha se mantém com pesos iguais e com o peso da UX mobile
   dobrado; só muda se consistência e manutenção pesarem menos de ~34 %.
4. **Validação por medição** (*cold start* e fluidez em Android intermediário), com plano de
   saída para React Native.

Evidência concreta: a foto e o ditado já usam APIs Web padrão (`<input capture>`,
`MediaRecorder`) e rodam na WebView do Capacitor só com a declaração de permissões. Em Flutter
ou React Native, a captura e a revisão teriam de ser reescritas.

---

## 8. Modelo de dados (entidades principais)

Resumo das entidades GORM / tabelas MySQL. Esquema completo: [`guidelines-database.md`](guidelines-database.md).

| Entidade | Papel |
|---|---|
| **User** | Usuário/paciente: dados, métricas (peso, altura, gênero, data de nascimento), nível de atividade, meta (perder/manter/ganhar), tipo de dieta, alergias, calorias gastas |
| **Nutritionist** | Nutricionista: dados, e-mail e CRN (registro profissional) únicos |
| **NutritionistPatient** | Tabela-ponte do vínculo nutricionista ↔ paciente |
| **PatientInvite** | Convite por e-mail (Pendente/Aceito/Recusado) que origina o vínculo |
| **UserFood** | Alimento (nome, peso, macros); `CreatedBy` distingue criado pelo usuário ou pelo nutri |
| **FoodMealType** | Tags de refeição de um alimento (café/almoço/lanche/janta), definidas pelo nutri ao prescrever |
| **UserDayMeal** + **MealFood** | Refeição de um dia (café/almoço/lanche/janta) e seus alimentos com quantidade |
| **NutritionistPatientFood** | Alimentos prescritos pelo nutricionista a um paciente |
| **PatientFoodSubstitution** | Substituições entre alimentos prescritos ao paciente, gravadas nos dois sentidos e só para aquele paciente. Saem com a prescrição do alimento e no desvínculo |
| **PatientNutritionGoal** + **PatientMealCalorieGoal** | Limites definidos pelo nutri: macros do dia (nulo = não definido) e kcal por refeição. O limite de calorias do dia não é gravado: é a soma das quatro refeições, quando todas têm limite, e tem prioridade sobre a estimativa do paciente. Saem no desvínculo |
| **PatientMealNote** | Anotação do nutri sobre como montar cada refeição, texto livre de até 2000 caracteres, no máximo uma por refeição e independente do limite de calorias. Sai no desvínculo |
| **Consultation** | Consulta: título, anotações, observações, próximos passos, peso, medidas, **AISummary**, status (Em andamento/Finalizada), data |
| **UserAiHistory** | Registro de cada interação de IA do paciente (substituição, sugestão, equivalência): tipo, input, contexto do usuário e output (JSON) |
| **AiHistoryFeedback** | Avaliação (concorda/discorda) e comentário do nutri sobre uma interação, com estado de leitura do paciente. Sai no desvínculo |
| **ChatMessage** | Mensagem do chat entre nutri e paciente: par, autor (paciente/nutri), texto de até 2000 caracteres, leitura pelo destinatário e data de edição. **Fica** no desvínculo, inacessível até um novo vínculo do mesmo par |

---

## 9. Mapa Conceito → Seção do artigo

> O TCC será escrito em **formato de artigo** e o sistema Go + Angular é o **MVP** que o
> demonstra. A estrutura abaixo segue as seções típicas de um artigo acadêmico (texto enxuto),
> não capítulos de monografia.

| Seção do artigo | Conteúdo / onde buscar |
|---|---|
| **Resumo / Abstract** | Síntese de seções 1–2 (problema, objetivo, diferencial) + principais resultados do MVP |
| **Introdução** | Seções 1 e 2 (visão geral, problema, justificativa, objetivo, diferencial) + `Objetivo.md` |
| **Referencial teórico / Trabalhos relacionados** | Seção 3 (DietBox, WebDiet, Nutrio, MyFitnessPal) + conceitos de adesão a dietas, IA/PLN (seção 6) + `Pesquisa de mercado...md` |
| **Materiais e métodos** | Seção 7 (arquitetura do MVP) + docs técnicos (`backend-architecture.md`, `guidelines-frontend.md`, `guidelines-database.md`); arquitetura alvo, stack e decisões (`arquitetura-alvo.md`); descrever que se trata de um protótipo funcional (MVP) |
| **Resultados e discussão** | Seções 5, 6, 8 — funcionalidades implementadas no MVP, fluxo de IA e modelo de dados; capturas de tela do app como evidência |
| **Considerações finais / Trabalhos futuros** | Seção 10 |

> Em artigo, os "objetivos específicos" e a "pesquisa de mercado" costumam ser parágrafos
> dentro de Introdução e Referencial — não seções próprias. Mantenha o texto conciso.

---

## 10. Trabalhos futuros

Itens previstos como expansão (do `Objetivo.md` e dos status 🔭/🟡 da seção 5):

- Levar o registro por **foto, texto e voz** para o histórico de IA, permitindo que o
  nutricionista avalie também essas propostas (hoje ficam fora do ciclo de supervisão).
- **Receitas inteligentes** geradas por IA (meta calórica + restrições + preferências).
- **Gamificação**: recompensas visuais por metas e compartilhamento em redes sociais.
- **Reportar** sugestões de IA ao nutricionista ou ao sistema.
- **Interpretação automática de exames laboratoriais** e **destaque de resultados críticos**.
- **Consultas remotas** integradas à plataforma.
- **Pagamento direto** pelos serviços do nutricionista.
- Acompanhamento de **composição corporal** com pesagens contínuas (hoje parcial).
- **Aplicativo Android/iOS** do paciente em **Angular + Capacitor** (hoje SPA web responsiva).
  Arquitetura, justificativa da stack e roadmap em [`arquitetura-alvo.md`](arquitetura-alvo.md).
