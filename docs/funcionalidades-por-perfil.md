# Funcionalidades por Perfil — Nutritiouz

> **Escopo deste documento.** Descreve as funcionalidades **efetivamente implementadas** no
> código-fonte do repositório (frontend Angular 21 + API Go/Gin/GORM + MySQL 8), organizadas
> pelos dois perfis de usuário do sistema. Funcionalidades idealizadas mas ainda não
> construídas não são descritas aqui — a Seção 5 apenas as registra como delimitação de
> escopo, para uso na seção de "Trabalhos Futuros" do artigo.
>
> **Documentos relacionados:** [`especificacao-requisitos.md`](especificacao-requisitos.md) ·
> [`casos-de-uso.md`](casos-de-uso.md) · [`backend-architecture.md`](backend-architecture.md) ·
> [`guidelines-database.md`](guidelines-database.md) · [`guidelines-frontend.md`](guidelines-frontend.md)

---

## 1. Visão geral dos perfis

O Nutritiouz implementa **dois perfis mutuamente exclusivos**, com árvores de rota,
serviços e credenciais completamente separados. Não há perfil de administrador.

| Aspecto | Perfil **Usuário / Paciente** | Perfil **Nutricionista** |
|---|---|---|
| Entidade persistida | `User` | `Nutritionist` |
| Endpoint de cadastro | `POST /api/user` | `POST /api/nutritionist` |
| Endpoint de login | `POST /api/auth/signIn` | `POST /api/auth/nutritionist/signIn` |
| *Claim* `role` no JWT | `"user"` | `"nutritionist"` |
| Validade da sessão | 30 dias | 24 horas |
| *Middleware* de proteção | `RequireAuth` | `RequireNutritionistAuth` |
| *Guard* de rota (frontend) | `authGuard` | `nutritionistGuard` |
| Rota inicial após login | `/` (diário do dia) | `/nutritionist/patients` |
| Plataforma-alvo do layout | Mobile-first (SPA responsiva) | Web (desktop) |
| Consome funcionalidades de IA? | Sim, diretamente (4 recursos) | Sim, indiretamente (resumo de consulta) |

Ambos os perfis compartilham o mesmo mecanismo de autenticação: **JWT assinado em HS256,
transportado em cookie `Authorization` `HttpOnly` + `Secure` + `SameSite=Lax`**. O
interceptador HTTP do frontend (`DefaultInterceptor`) injeta `withCredentials: true` em
todas as requisições, de modo que nenhum serviço manipula o token explicitamente.

O `authGuard` redireciona um nutricionista autenticado que tente acessar rotas de usuário
para `/nutritionist/patients`, e o `nutritionistGuard` redireciona um usuário comum para
`/auth/login`. Isso torna os dois perfis **incomunicáveis pela navegação**.

---

## 2. Perfil Usuário / Paciente

### 2.1 Conta e perfil nutricional

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| U-01 | **Cadastro em 3 etapas** | Formulário em `mat-stepper`: (1) dados pessoais — nome, altura, peso, gênero, data de nascimento; (2) preferências — nível de atividade, objetivo, tipo de dieta, alergias, meta calórica; (3) credenciais — e-mail e senha com confirmação. | `register.component.ts`, `user-form.service.ts` → `POST /api/user` |
| U-02 | **Cálculo automático da meta calórica** | A meta diária (`caloriesBurned`) é calculada no cliente pela equação de **Mifflin-St Jeor** e ajustada por um multiplicador de atividade (1,25 sedentário / 1,35 moderado / 1,50 intenso). O campo fica desabilitado no formulário e é recalculado reativamente a cada mudança nos dados de entrada. | `calorie-calculator.service.ts` (`UserDataCalculatorService`) |
| U-03 | **Autenticação** | Login por e-mail e senha; a senha é verificada com `bcrypt.CompareHashAndPassword`. Em caso de sucesso, o cookie de sessão é emitido com validade de 30 dias. | `login.component.ts` → `POST /api/auth/signIn` |
| U-04 | **Restauração de sessão** | Na inicialização da SPA, antes de qualquer rota ser ativada, o `AppComponent` consulta `GET /api/sessionInfo` e popula o `AppContext` com o usuário, o papel e a data corrente do servidor (UTC−3). Os *guards* aguardam esse `Observable` antes de decidir. | `app.component.ts`, `session-info.service.ts`, `create-app-guard.ts` |
| U-05 | **Visualização do perfil** | Tela `/profile` exibe os dados pessoais e nutricionais em cartão reutilizável (`PersonalDataCardComponent`, compartilhado com a tela de detalhe do paciente vista pelo nutricionista). | `user-profile.component.ts` |
| U-06 | **Edição do perfil** | Tela `/profile/edit` permite alterar nome, e-mail, altura, peso, alergias, tipo de dieta, objetivo, nível de atividade e meta calórica. A senha é opcional: só é re-hasheada quando informada. | `user-profile-edit.component.ts` → `PUT /api/user` |
| U-07 | **Exclusão da conta** | Remoção do registro `User`; as tabelas dependentes (`UserDayMeal`, `UserAiHistory`, `NutritionistPatient`, `NutritionistPatientFood`, `Consultation`) removem em cascata por chave estrangeira. | `DELETE /api/user` |
| U-08 | **Encerramento de sessão** | Diálogo de confirmação seguido da expiração do cookie (`maxAge = -1`) e limpeza do `AppContext`. | `POST /api/auth/logout` |

**Atributos do perfil nutricional armazenados** (usados como contexto para a IA):
idade derivada da data de nascimento, peso (kg), altura (cm), gênero (`Masculino`/`Feminino`),
nível de atividade (3 níveis), objetivo (`Perder` / `Manter` / `Ganhar peso`), tipo de dieta
(`Tradicional` / `Vegetariana` / `Vegana`), meta calórica diária, alergias (texto livre) e
país (fixado em `"Brasil"` pelo backend).

### 2.2 Registro alimentar (diário)

A tela inicial (`/`, `UserDayComponent`) é o diário do dia: um acordeão com as quatro
refeições — **Café da manhã, Almoço, Lanche e Jantar** — e os totalizadores de calorias,
proteínas, carboidratos e gorduras.

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| U-09 | **Adicionar alimento a uma refeição** | Diálogo com nome, peso em gramas, quantidade e os quatro macronutrientes. A refeição do dia é criada sob demanda: o backend faz *find-or-create* de `UserDayMeal` pela chave (`user_id`, `day`, `type`). | `user-meal-form.component.ts` → `POST /api/meal/food` |
| U-10 | **Autocompletar por alimentos já usados** | Busca com *debounce* de 300 ms a partir de 3 caracteres. Retorna no máximo 5 itens, **um por nome** (as várias porções do mesmo alimento viram uma sugestão: a prescrita, senão a mais usada), combinando os alimentos que o usuário já comeu e os **prescritos pelo nutricionista** (estes marcados com a *flag* `byNutritionist`). | `GET /api/food/search?q=` |
| U-11 | **Editar um alimento já registrado** | Reabre o diálogo com os valores preenchidos. Regra de integridade: se o alimento estiver referenciado por mais de uma refeição, a alteração gera um **novo** `UserFood` em vez de mutar o compartilhado. | `SaveMealFoodHandler` |
| U-12 | **Remover alimento da refeição** | Remove a linha de `MealFood`. O `UserFood` só é apagado se não estiver em nenhuma outra refeição **e** não estiver vinculado a nenhum paciente por um nutricionista — evitando órfãos na tabela-ponte. | `DELETE /api/meal/food?mealId=&foodId=` |
| U-13 | **Navegar entre dias** | *Chip* de data (`DatapickerChipComponent`) recarrega o diário para a data escolhida. | `GET /api/meal?day=YYYY-MM-DD` |
| U-14 | **Janela de edição restrita** | A UI só habilita edição para **hoje e ontem** (`isEditableDate`), preservando a integridade do histórico. Datas anteriores são somente-leitura. | `user-day.component.ts` |
| U-15 | **Totais reativos do dia** | `UserMealStore` (store baseada em *signals*) expõe `totalCalories`, `totalProteins`, `totalCarbs` e `totalFats` como `computed`, ponderados pela quantidade de cada alimento. | `user-meal.store.ts` |

### 2.3 Recursos de Inteligência Artificial

Os quatro recursos de IA disponíveis ao usuário são acionados de dois pontos: o botão
"buscar nutrientes" dentro do formulário de alimento (U-16) e o botão flutuante de IA da
tela do dia (`user-day`), que se expande em botões para as três operações restantes — além
do registro por foto e por descrição (texto ou voz), quando a data é editável.

| # | Funcionalidade | Entrada | Saída | Endpoint |
|---|---|---|---|---|
| U-16 | **Estimativa de macronutrientes** | Nome do alimento + peso em gramas | Calorias, proteínas, carboidratos e gorduras, preenchidos automaticamente no formulário (campos permanecem editáveis) | `POST /api/ai/food/macro` |
| U-17 | **Substituição inteligente de alimento** | Nome do alimento + **motivo opcional** em texto livre (ex.: *"não quero mais comer arroz"*) | Exatamente **3 substituições** com nome, peso, macros e justificativa individual, além de uma explicação geral | `POST /api/ai/food/replace` |
| U-18 | **Escolha do melhor alimento entre candidatos** | Lista de **2 a 10** nomes de alimentos digitados pelo usuário | **1 alimento** selecionado dentre os candidatos, com macros, motivo da escolha e explicação | `POST /api/ai/food/suggestion` |
| U-19 | **Equivalência calórica** | Alimento de origem (nome, peso, calorias — preenchível pelo autocomplete) + nome do alimento-alvo | Quantidade em gramas do alimento-alvo com equivalência calórica, seus macros e a explicação do cálculo | `POST /api/ai/food/swap` |

**Aproveitamento do resultado (U-20).** Os resultados de U-17, U-18 e U-19 são exibidos no
`FoodAiResultDialogComponent`. Ao selecionar um item, o usuário é levado ao formulário de
alimento **já pré-preenchido** com os valores sugeridos, podendo registrá-lo no diário em um
único passo. O ciclo *"pedir sugestão → aceitar → registrar"* é, portanto, fechado dentro do
aplicativo.

**Contexto enviado à IA.** Para U-17, U-18 e U-19 o backend monta e envia o perfil do usuário
(`buildUserProfile`): idade, peso, altura, gênero, nível de atividade, objetivo, calorias
diárias, alergias e país. O *prompt* de sistema instrui explicitamente o modelo a **respeitar
alergias e restrições**, **não inventar valores nutricionais** (referenciando as tabelas TACO
e USDA), **não diagnosticar nem prescrever dietas clínicas**, priorizar alimentos
culturalmente compatíveis com o país e **não citar de volta os dados pessoais** do usuário.

**Registro do histórico (U-21).** Toda interação de U-17, U-18 e U-19 é persistida em
`UserAiHistory` com três colunas JSON: `input` (a requisição), `user_context` (o perfil
enviado ao modelo) e `output` (a resposta). Esse registro é o que alimenta a aba de auditoria
do nutricionista (N-09) e constitui a base de dados para avaliação empírica das respostas da
IA no artigo. A falha ao gravar o histórico é registrada em log mas **não** interrompe a
resposta ao usuário.

> **Nota sobre U-16.** A estimativa de macronutrientes é o único recurso de IA que **não**
> grava histórico e **não** recebe o perfil do usuário — ela é uma consulta puramente
> factual a valores de tabela nutricional, com um *prompt* de sistema próprio e mais restrito.

### 2.4 Acompanhamento de progresso

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| U-22 | **Dashboard de 7 ou 30 dias** | Gráfico de barras (Chart.js / `ng2-charts`) com o consumo calórico diário, sobreposto por uma linha tracejada com a meta. Barras que ultrapassam a meta são destacadas em vermelho. Dias sem registro são preenchidos com zero, garantindo continuidade do eixo. | `user-dashboard.component.ts` → `GET /api/meal/range?from=&to=` |
| U-23 | **Indicadores agregados** | Total e **média** de calorias (média calculada apenas sobre dias com registro, evitando distorção), totais de proteínas, carboidratos e gorduras, e saldo calórico médio diário em relação à meta. | `user-dashboard.component.ts` |
| U-24 | **Estimativa de variação de peso** | Converte o saldo calórico acumulado no período em quilogramas, usando a constante `KCAL_PER_KG = 7700`. | `user-dashboard.component.ts` |
| U-25 | **Renderização condicional do gráfico** | O gráfico só é instanciado em viewports ≥ 800 px (`BreakpointObserver`); abaixo disso apenas os indicadores numéricos são exibidos, mantendo o Chart.js fora do DOM em telas pequenas. | `user-dashboard.component.ts` |

A agregação por dia é feita **no banco**, por uma consulta SQL única com `SUM(...) * quantity`
e `GROUP BY day`, e não no cliente — o intervalo é limitado a 366 dias.

### 2.5 Relacionamento com o nutricionista

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| U-26 | **Recebimento de convite** | Ao inicializar a SPA, um usuário autenticado tem seus convites pendentes consultados automaticamente. Cada convite abre um diálogo modal `disableClose` com o nome do nutricionista; múltiplos convites são processados **sequencialmente** (`concatMap`). Falhas nessa verificação são silenciosas, por ser um fluxo não-crítico. | `invite-notification.service.ts` → `GET /api/user/invites` |
| U-27 | **Aceite ou recusa do convite** | O aceite cria o vínculo `NutritionistPatient` e muda o status do convite para *aceito*; a recusa apenas marca o convite como *recusado*. **Pela via do convite o vínculo depende sempre do consentimento explícito do paciente** — o nutricionista não consegue acessar nenhum dado antes disso. A outra via é N-16, em que a própria conta é criada pelo profissional. | `PUT /api/user/invites/:id` |
| U-30 | **Desvinculo do nutricionista** | No perfil, o paciente encerra o acompanhamento a qualquer momento, inclusive quando foi o próprio nutricionista que criou sua conta (N-16). A conta, o diário e o histórico continuam sendo dele; saem as prescrições daquele profissional e o feedback que ele deixou. | `user-profile.component.ts` → `DELETE /api/user/nutritionist` |
| U-28 | **Consumo do plano prescrito** | Alimentos cadastrados pelo nutricionista aparecem no autocomplete do diário do paciente, sinalizados com `byNutritionist = true`. | `SearchUserFoodHandler` |
| U-29 | **Leitura do feedback sobre as interações com a IA** | Indicador abaixo do ícone do nutricionista na barra superior enquanto houver feedback não lido; o ícone só existe quando há vínculo. A tela lista, em ordem cronológica **crescente**, apenas as interações que receberam feedback, cada uma com a solicitação, a resposta da IA e, abaixo, a avaliação, o comentário quando houver e a data. É **somente leitura** — o paciente não responde aqui; a conversa livre entre os dois é trabalho futuro. Abrir a tela marca tudo como lido em uma única operação, sem exigir rolagem até o fim nem abrir item por item. | `nutritionist-feedback.component.ts` → `GET /api/user/ai-feedback`, `GET .../unread`, `POST .../read` |

---

## 3. Perfil Nutricionista

### 3.1 Conta e acesso

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-01 | **Cadastro profissional** | Nome, e-mail, telefone, **CRN** e senha (mínimo 6 caracteres). O e-mail é verificado contra as tabelas `Nutritionist` **e** `User`, impedindo colisão entre os dois espaços de identidade. O CRN tem restrição `UNIQUE` no banco. | `nutritionist-register.component.ts` → `POST /api/nutritionist` |
| N-02 | **Autenticação** | Login próprio, emitindo JWT com `role = "nutritionist"` e validade de **24 horas** (mais curta que a do paciente, coerente com o uso profissional em desktop). | `POST /api/auth/nutritionist/signIn` |

### 3.2 Gestão de pacientes

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-03 | **Listagem de pacientes** | Lista todos os usuários vinculados via `NutritionistPatient`. É a rota inicial do perfil. | `patient-list.component.ts` → `GET /api/nutritionist/patients` |
| N-04 | **Convite de paciente por e-mail** | O nutricionista informa o e-mail. O sistema exige que **já exista uma conta de usuário** com aquele e-mail, recusa duplicidade de vínculo e recusa um segundo convite pendente para o mesmo destinatário. | `invite-dialog.component.ts` → `POST /api/nutritionist/invite` |
| N-16 | **Cadastro de paciente já vinculado** | Para quem ainda **não tem conta**: o nutricionista abre `/nutritionist/patients/new`, que reaproveita a tela de cadastro do usuário (mesmos três passos e mesmas validações), e a conta nasce ligada a ele. Conta e vínculo saem da mesma transação e não há convite a aceitar — as credenciais são entregues ao paciente, que pode desfazer o vínculo depois (U-30). | `register.component.ts` (`data.patientOfNutritionist`) → `POST /api/nutritionist/patients` |
| N-17 | **Remoção de paciente** | Encerra o acompanhamento pelo lado do profissional, liberando o paciente para outro vínculo. Remove as próprias prescrições e o feedback; preserva as consultas como histórico clínico. | `patient-list.component.ts` → `DELETE /api/nutritionist/patients/:id` |
| N-05 | **Ficha do paciente** | Tela `/nutritionist/patients/:id` com os dados pessoais e nutricionais (mesmo componente de cartão usado no perfil do próprio usuário), o cartão de resumo geral e três abas: alimentos prescritos, histórico de IA e acesso ao histórico de consultas. | `patient-detail.component.ts` → `GET /api/nutritionist/patients/:id` |

**Controle de acesso.** Todos os endpoints do perfil validam, antes de qualquer leitura ou
escrita, se o `:id` do paciente pertence ao nutricionista autenticado
(`verifyPatientOwnership`), respondendo `404 Not Found` caso contrário. Essa verificação é
aplicada de forma sistemática em alimentos, histórico de IA e consultas.

### 3.3 Prescrição de alimentos (plano alimentar)

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-06 | **Cadastrar alimento para o paciente** | Nome, peso e macros. Cria um `UserFood` com `created_by` = id do nutricionista e uma linha na tabela-ponte `NutritionistPatientFood` ligando nutricionista, paciente e alimento. | `nutritionist-food-form.component.ts` → `POST /api/nutritionist/patients/:id/foods` |
| N-07 | **Editar e remover alimento prescrito** | Edição valida a propriedade pela tabela-ponte. A remoção apaga o vínculo e, apenas se o alimento não estiver em nenhuma refeição nem vinculado a outro paciente, apaga também o `UserFood`. | `PUT` / `DELETE .../foods/:foodId` |
| N-08 | **Listar e buscar alimentos prescritos** | Listagem por paciente (ordenada por data de criação decrescente) e busca global entre os alimentos do nutricionista, a partir de 3 caracteres, limitada a 5 resultados — permitindo reaproveitar prescrições entre pacientes. | `GET .../foods`, `GET /api/nutritionist/foods/search?q=` |

Os alimentos prescritos aparecem no autocomplete do paciente (U-10/U-28), fechando o ciclo
entre a prescrição profissional e o registro alimentar cotidiano.

### 3.4 Auditoria do uso de IA pelo paciente

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-09 | **Histórico de interações com a IA** | Aba que lista as até 200 interações mais recentes do paciente com os recursos de IA, em ordem cronológica decrescente. Cada entrada é **normalizada** pelo backend para a forma `{ explanation, items[] }`, independentemente de ter vindo de uma sugestão, uma substituição ou uma equivalência calórica; a requisição original é preservada com o formato próprio de cada tipo, para renderização diferenciada. Entradas cujo JSON armazenado não pode ser interpretado são descartadas silenciosamente, com log no servidor. | `ai-history-tab.component.ts` → `GET /api/nutritionist/patients/:id/ai-history` |

| N-15 | **Feedback sobre as interações com a IA** | Cada entrada do histórico aceita concordância, discordância e comentário em texto livre, nas três combinações válidas — só avaliação, só comentário ou ambos. A avaliação ocupa **um único campo**, então concordar e discordar são mutuamente exclusivos e a troca é uma operação só; tocar na avaliação ativa a remove. Há **no máximo um feedback por nutricionista e interação**, garantido pelo índice `unique_feedback_per_interaction` e não pela checagem no handler. Sem avaliação e sem comentário o registro é apagado, de modo que "nunca avaliado" e "avaliado e limpo" fiquem indistinguíveis. O comentário é gravado só em confirmação explícita, e falhas preservam na tela o último estado confirmado pelo servidor. | `ai-feedback-controls.component.ts` → `PUT/DELETE /api/nutritionist/patients/:id/ai-history/:historyId/feedback` |

Juntas, essas duas funcionalidades materializam o requisito de **supervisão profissional
sobre as recomendações automatizadas**: o nutricionista verifica o que a IA sugeriu ao seu
paciente, com qual contexto, corrige o plano se discordar — e agora também devolve esse
juízo ao paciente pelo mesmo canal em que a recomendação foi dada (U-29), fechando o ciclo.

### 3.5 Consultas

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-10 | **Registrar consulta** | Formulário com título (obrigatório), anotações, observações importantes, próximos passos, peso, medidas corporais e data da consulta. Nasce com status **Em andamento**. | `consultation-detail.component.ts` → `POST .../consultations` |
| N-11 | **Editar consulta em andamento** | Atualização de todos os campos. Tentar editar uma consulta já finalizada retorna `409 Conflict` — a consulta finalizada é **imutável**. | `PUT .../consultations/:consultationId` |
| N-12 | **Finalizar consulta com resumo gerado por IA** | Ao finalizar, o sistema aceita edições de última hora, muda o status para **Finalizada** e dispara a geração de um resumo clínico-nutricional. O *prompt* recebe os dados da consulta atual **e o resumo da consulta finalizada anterior**, produzindo um texto que destaca a **evolução** do paciente (variação de peso, adesão aos próximos passos anteriores). | `POST .../consultations/:consultationId/finalize` |
| N-13 | **Histórico de consultas** | Lista até 200 consultas do paciente com uma projeção leve (título, status, peso, data e um *booleano* `hasSummary`), omitindo os campos de texto pesados. | `consultation-history.component.ts` → `GET .../consultations` |
| N-14 | **Cartão de resumo geral** | Exibe, no topo da ficha do paciente, o resumo da **última consulta finalizada**. Quando não há nenhuma, retorna `200 OK` com um cartão de campos vazios (`consultationId` nulo), e não um erro. | `consultation-summary-card.component.ts` → `GET .../consultation-summary` |

**Degradação controlada (N-12).** Se a chamada à OpenAI falhar após as tentativas de
*retry*, ou se a resposta não for um JSON válido, `generateConsultationSummary` registra o
erro e retorna string vazia. A consulta é **finalizada mesmo assim**, e a interface avisa:
*"Consulta finalizada, mas o resumo de IA não pôde ser gerado"*. A indisponibilidade do
provedor externo nunca bloqueia o trabalho clínico.

---

## 4. Matriz comparativa de funcionalidades

| Funcionalidade | Usuário / Paciente | Nutricionista |
|---|:---:|:---:|
| Cadastro e autenticação próprios | ● | ● |
| Edição do perfil nutricional | ● | ○ |
| Exclusão da própria conta | ● | ○ |
| Registro alimentar diário | ● | ○ |
| Navegação entre dias do diário | ● | ○ |
| Estimativa de macros por IA | ● | ○ |
| Substituição de alimento por IA | ● | ○ |
| Melhor alimento entre candidatos (IA) | ● | ○ |
| Equivalência calórica por IA | ● | ○ |
| Dashboard de progresso | ● | ○ |
| Cadastrar alimentos para terceiros | ○ | ● |
| Convidar / vincular contraparte | ○ | ● |
| Aceitar ou recusar vínculo | ● | ○ |
| Consultar dados de outro usuário | ○ | ● |
| Auditar histórico de IA de terceiros | ○ | ● |
| Registrar e finalizar consultas | ○ | ● |
| Resumo de consulta gerado por IA | ○ | ● |
| Avaliar e comentar interações de IA | ○ | ● |
| Ler o feedback sobre as próprias interações | ● | ○ |

● implementado para o perfil  ○ não disponível para o perfil

---

## 5. Delimitação de escopo da versão documentada

Os itens abaixo constam da concepção do produto (ver [`Objetivo.md`](Objetivo.md) e
[`TCC - App Nutricional - Notes.md`](TCC%20-%20App%20Nutricional%20-%20Notes.md)) mas **não
possuem implementação** no código analisado. São registrados aqui exclusivamente para
delimitar com precisão o que o protótipo cobre — e, no artigo, para compor a seção de
trabalhos futuros.

- Registro alimentar por **voz** ou por **imagem** (a entrada é textual em todas as telas).
- **Gamificação**: recompensas, metas semanais e compartilhamento em redes sociais.
- **Receitas** geradas por IA a partir da meta calórica e das restrições.
- **Conversa livre** entre paciente e nutricionista. O canal existente é de mão única: o
  profissional avalia e comenta as interações com a IA (N-15) e o paciente lê (U-29), sem
  poder responder.
- **Aplicativos nativos** Android/iOS; a entrega atual é uma SPA web responsiva.
- **Gravação e transcrição automática** de consultas (o registro da consulta é digitado).
- Armazenamento e **interpretação de exames** laboratoriais.
- **Monetização**: planos, limites de uso da IA por plano, anúncios e pagamentos.
- **Recuperação de senha** e verificação de e-mail.
- Registro de **pesagens periódicas** pelo próprio paciente — o peso é atualizado apenas no
  perfil (U-06) e nas consultas (N-10); a estimativa de variação de peso do dashboard (U-24)
  é **calculada a partir do saldo calórico**, não medida.

---

*Documento gerado a partir da análise do código-fonte do repositório. Última revisão: agosto de 2026.*
