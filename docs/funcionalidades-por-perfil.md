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
| Consome funcionalidades de IA? | Sim, diretamente (4 recursos de consulta + registro por foto, texto e voz) | Sim: resumo de consulta e estimativa de macros ao prescrever |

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
| U-06 | **Edição do perfil** | Tela `/profile/edit` permite alterar nome, e-mail, altura, peso, alergias, tipo de dieta, objetivo, nível de atividade e meta calórica. A senha é opcional: só é re-hasheada quando informada. O peso aceita uma casa decimal e alimenta o histórico de peso (U-38). | `user-profile-edit.component.ts` → `PUT /api/user` |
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
| U-35 | **Seleção em lote de alimentos já usados** | Botão de lista no cabeçalho de cada refeição abre o catálogo (próprios + prescritos, até 500). O usuário marca vários alimentos, com quantidade individual, e grava tudo numa operação; os que já estão na refeição vêm pré-selecionados e têm a quantidade substituída, não somada. Nada é escondido, só ordenado para a refeição-alvo: primeiro os que o nutricionista marcou para ela (N-18), depois os que o paciente já registrou nela, depois o resto. A lista (busca e linhas) é a mesma da escolha de substituições do nutricionista (N-24). | `FoodPickerDialogComponent`, `FoodSelectListComponent` → `GET /api/food`, `POST /api/meal/food/batch` |
| U-36 | **Macros acompanham o peso** | Ao escolher um alimento no autocomplete e mudar o peso, calorias e macros são recalculados proporcionalmente à porção de origem. O mesmo vale na revisão do registro por foto/texto e no formulário do nutricionista (N-06). | `PortionScaler` (`shared/portion-scaler.ts`) |
| U-15 | **Totais reativos do dia** | `UserMealStore` (store baseada em *signals*) expõe `totalCalories`, `totalProteins`, `totalCarbs` e `totalFats` como `computed`, ponderados pela quantidade de cada alimento. | `user-meal.store.ts` |
| U-40 | **Limites do nutricionista no diário** | Quando o nutricionista define limites (N-20 a N-22), o diário os mostra: o limite de calorias do dia (a soma dos limites das quatro refeições, quando todas têm limite — N-20) vira o teto do anel de calorias no lugar da estimativa do paciente, cada macro com valor definido aparece como "Xg / Yg" e cada refeição com limite mostra "X / Y kcal" no cabeçalho (em vermelho quando passa do limite em mais de 50 kcal). A refeição com limite aparece mesmo sem nada registrado, com o botão de adicionar em lote. O que não foi definido não aparece. Os limites são só o valor atual: dias passados mostram o limite vigente. | `UserGoalsService`, `NutrientItemComponent`, `MealCardComponent` → `GET /api/user/goals` |
| U-42 | **Anotações do nutricionista na refeição** | Quando o nutricionista deixa uma anotação de como montar a refeição (N-23), o cabeçalho do cartão ganha um ícone de nota; tocar nele abre a anotação, só para leitura, com as quebras de linha do jeito que ele escreveu ("100g de proteína; 60g de arroz ou macarrão; 50g de feijão"). O ícone aparece em qualquer dia, inclusive fora da janela de edição, e a refeição com anotação ganha cartão mesmo sem nada registrado. Refeição sem anotação não tem ícone. | `UserDayComponent`, `MealNoteViewDialogComponent` → `GET /api/user/meal-notes` |
| U-43 | **Substituir pelo que o nutricionista liberou** | Quando o nutricionista liga alimentos como substituições (N-24), o alimento da refeição que tem alguma ganha um botão de substituir no próprio cartão, dentro da janela de edição. O botão abre a janela "Substituir" com o nome do alimento entre aspas e o cartão de cada substituto, já com as porções do alimento que sai; o paciente escolhe um e confirma, e a troca acontece no mesmo lugar da refeição ("Alimento substituído"), mantendo as porções — se o substituto já estava na refeição, as porções se somam. Vale para o alimento como foi prescrito: uma porção com o peso alterado pelo paciente não tem substituições. Não é a substituição por IA (U-17): a opção é a que o nutricionista definiu. | `FoodCardComponent`, `FoodSubstituteDialogComponent` → `GET /api/user/food-substitutes`, `POST /api/meal/food/substitute` |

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

**Registro por foto, texto e voz.** Três modos de registro em que a IA propõe os alimentos e o
usuário confirma. Todos terminam na mesma revisão (U-34); nada é gravado antes dela, e a
imagem e o áudio não são armazenados.

| # | Funcionalidade | Entrada | Saída | Onde está implementada |
|---|---|---|---|---|
| U-31 | **Registro por foto do prato** | Foto tirada pela câmera traseira ou escolhida na galeria (menu com as duas opções). O cliente reduz o maior lado a 1 024 px e reexporta em JPEG antes do envio | Até 10 alimentos separados, cada um com nome, peso e macros, e uma explicação | `onPhotoSelected`, `resizeImage` → `POST /api/ai/food/photo` |
| U-32 | **Registro por descrição** | Texto livre de até 1 000 caracteres (*"almocei arroz, feijão e um filé de frango"*) | Mesmo formato do registro por foto | `FoodTextDialogComponent` → `POST /api/ai/food/text` |
| U-33 | **Ditado da descrição** | Gravação do microfone de até 60 s (para sozinha no limite), dentro do diálogo de descrição | O texto transcrito é acrescentado ao campo, onde pode ser corrigido antes do envio; dá para ditar aos poucos | `AudioRecorderService` → `POST /api/ai/food/transcribe` |
| U-34 | **Revisão antes de gravar** | Alimentos propostos pela IA, com a foto ou a descrição de origem no topo | O usuário escolhe a refeição (sem valor padrão), ajusta ou remove itens e salva tudo de uma vez; "Descartar" só fecha. Porção idêntica já existente é reaproveitada | `FoodBatchResultDialogComponent` → `POST /api/meal/food/batch/new` |

Essas interações **não** entram no histórico de IA (`UserAiHistory`): o nutricionista vê os
alimentos que o paciente confirmou no diário, mas não a foto, a descrição nem a proposta
original da IA.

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
| U-22 | **Dashboard de 7 ou 30 dias** | Gráfico de barras (Chart.js / `ng2-charts`) com o consumo calórico diário, sobreposto por uma linha tracejada "Limite" (o limite de calorias do nutricionista ou, sem ele, a estimativa do paciente — U-41). Barras que ultrapassam o limite são destacadas em vermelho. Dias sem registro são preenchidos com zero, garantindo continuidade do eixo. | `user-dashboard.component.ts` → `GET /api/meal/range?from=&to=` |
| U-23 | **Indicadores agregados** | Total e **média** de calorias (média calculada apenas sobre dias com registro, evitando distorção), totais de proteínas, carboidratos e gorduras, e saldo calórico médio diário em relação ao limite do dia ("Limite X kcal", U-41). | `user-dashboard.component.ts` |
| U-25 | **Renderização condicional do gráfico** | O gráfico só é instanciado em viewports ≥ 800 px (`BreakpointObserver`); abaixo disso apenas os indicadores numéricos são exibidos, mantendo o Chart.js fora do DOM em telas pequenas. | `user-dashboard.component.ts` |
| U-37 | **Excesso no anel de calorias** | Quando o consumo do dia passa da meta, o anel completo ganha uma segunda volta vermelha a partir do topo, proporcional ao excesso (a partir do dobro da meta o anel fica todo vermelho). Vale também para o histórico de refeições visto pelo nutricionista. | `CustomSpinnerComponent` |
| U-38 | **Histórico de peso, um registro por dia** | O peso do cadastro abre o histórico e cada alteração de peso, no perfil ou no histórico, entra nele; salvar o mesmo peso não registra nada. O peso pode mudar quantas vezes o paciente quiser, mas fica um registro por dia: alterar de novo no mesmo dia só atualiza o registro do dia. | `applyUserUpdate`, `applyWeightUpdate`, `saveDailyWeight` → `PUT /api/user`, `PUT /api/user/weight` |
| U-39 | **Dashboard do histórico de peso** | Tela `/historico-peso`, aberta pelo menu da home ou pelo perfil: peso atual, peso inicial, variação desde o início (verde quando segue o objetivo), gráfico de linha com o tempo real entre os registros e a lista de registros com a variação entre eles. O botão **Atualizar peso** abre uma dialog que salva só o peso e mostra a meta calórica recalculada, sem levar à edição do perfil. | `user-weight-history.component.ts`, `WeightUpdateDialogComponent` → `GET /api/user/weight-history`, `PUT /api/user/weight` |
| U-41 | **Limite do nutricionista no dashboard** | Se o nutricionista definiu o limite das quatro refeições, a soma delas é o limite de calorias do dia (N-20) e é o valor usado no indicador "Limite 2000 kcal", na linha tracejada "Limite", nos destaques e no saldo do dashboard, no lugar da estimativa do paciente. Com alguma refeição sem limite, não há limite do dia e o dashboard usa a estimativa do paciente (`caloriesBurned`) com os mesmos rótulos. | `user-dashboard.component.ts` → `GET /api/user/goals` |

A agregação por dia é feita **no banco**, por uma consulta SQL única com `SUM(...) * quantity`
e `GROUP BY day`, e não no cliente — o intervalo é limitado a 366 dias.

### 2.5 Relacionamento com o nutricionista

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| U-26 | **Recebimento de convite** | Ao inicializar a SPA, um usuário autenticado tem seus convites pendentes consultados automaticamente. Cada convite abre um diálogo modal `disableClose` com o nome do nutricionista; múltiplos convites são processados **sequencialmente** (`concatMap`). Falhas nessa verificação são silenciosas, por ser um fluxo não-crítico. | `invite-notification.service.ts` → `GET /api/user/invites` |
| U-27 | **Aceite ou recusa do convite** | O aceite cria o vínculo `NutritionistPatient` e muda o status do convite para *aceito*; a recusa apenas marca o convite como *recusado*. **Pela via do convite o vínculo depende sempre do consentimento explícito do paciente** — o nutricionista não consegue acessar nenhum dado antes disso. A outra via é N-16, em que a própria conta é criada pelo profissional. | `PUT /api/user/invites/:id` |
| U-30 | **Desvinculo do nutricionista** | No perfil, o paciente encerra o acompanhamento a qualquer momento, inclusive quando foi o próprio nutricionista que criou sua conta (N-16). A conta, o diário e o histórico continuam sendo dele; saem as prescrições daquele profissional, com as substituições entre elas, os limites de calorias e macronutrientes e as anotações das refeições que ele definiu e o feedback que ele deixou. As mensagens do chat (U-29) ficam guardadas, mas inacessíveis aos dois; reaparecem se o mesmo par voltar a se vincular. A confirmação avisa que o chat ficará indisponível. | `user-profile.component.ts` → `DELETE /api/user/nutritionist` |
| U-28 | **Consumo do plano prescrito** | Alimentos cadastrados pelo nutricionista aparecem no autocomplete do diário do paciente, sinalizados com `byNutritionist = true`. | `SearchUserFoodHandler` |
| U-29 | **Chat com o nutricionista** | Ícone de chat na barra superior da tela principal, com um ponto vermelho enquanto houver mensagem do nutricionista ou feedback sobre a IA não lido; o ícone só existe quando há vínculo e a contagem é recalculada a cada carga da tela principal. Abre `/chat-nutricionista` (substituiu a antiga tela somente leitura de feedback, `/feedback-nutricionista`): a conversa em ordem cronológica **crescente**, com separadores de dia ("Hoje", "Ontem", data) e um separador "Novas" no primeiro item não lido. Além das mensagens dos dois, cada interação com a IA que recebeu feedback aparece como item da conversa ("Seu nutricionista comentou uma resposta da IA"), com a solicitação, a resposta e, abaixo, a avaliação e o comentário, na data da última edição do feedback. O paciente escreve e envia (Enter envia só com teclado físico; no celular, quebra linha), até 2 000 caracteres; nada aparece antes de o servidor confirmar. Com a tela aberta, o que o nutricionista envia, edita ou exclui chega **em tempo real** (SSE). Abrir a tela marca mensagens e feedback como lidos numa única operação; o nutricionista **não** fica sabendo da leitura. | `nutritionist-chat.component.ts`, `shared/chat/` → `GET /api/user/chat`, `GET .../unread`, `POST .../read`, `GET .../stream`, `POST .../messages` |
| U-44 | **Editar e excluir as próprias mensagens** | Cada mensagem do próprio paciente tem um menu com **Editar** (o texto volta ao campo, com a faixa "Editando mensagem" e **Cancelar**) e **Excluir** (com confirmação: "A mensagem some da conversa para os dois. Não dá para desfazer."). A editada mostra "editada" para os dois lados; editar não a devolve a não lida. Mensagens do nutricionista não têm menu, e a API responde `404` a qualquer tentativa sobre elas. | `ChatThreadComponent` → `PUT` / `DELETE /api/user/chat/messages/:messageId` |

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
| N-17 | **Remoção de paciente** | Encerra o acompanhamento pelo lado do profissional, liberando o paciente para outro vínculo. Remove as próprias prescrições e as substituições entre elas, os limites de calorias e macronutrientes, as anotações das refeições e o feedback; preserva as consultas como histórico clínico e as mensagens do chat (N-25), que ficam inacessíveis aos dois até um eventual novo vínculo do mesmo par. | `patient-list.component.ts` → `DELETE /api/nutritionist/patients/:id` |
| N-05 | **Ficha do paciente** | Tela `/nutritionist/patients/:id` com os dados pessoais e nutricionais (mesmo componente de cartão usado no perfil do próprio usuário), o cartão de resumo geral e as abas **Perfil**, **Refeições** (plano alimentar, os limites de calorias e macronutrientes e as anotações das refeições, N-20 a N-23) e **Histórico de IA**, além do acesso ao histórico de consultas. Paciente e limites são carregados juntos. | `patient-detail.component.ts` → `GET /api/nutritionist/patients/:id`, `GET .../goals` |
| N-19 | **Histórico de refeições do paciente** | Botão na ficha abre `/nutritionist/patients/:id/meals`: o diário do paciente dia a dia, com a mesma interface do `user-day` (calendário, anel de calorias com a referência do paciente — o limite de calorias do dia (soma dos limites das quatro refeições, N-20), quando houver, senão a estimativa do paciente —, macros, acordeão de refeições), **somente leitura** — sem IA nem registro, edição ou remoção. Inclui o que o paciente registrou por foto, texto e voz. | `PatientMealHistoryComponent` → `GET /api/nutritionist/patients/:id/meals?day=` |
| N-25 | **Chat com o paciente** | Botão de chat ao lado do nome do paciente na ficha (N-05), com badge da quantidade de mensagens do paciente ainda não lidas (atualizado em tempo real, N-26). Abre `/nutritionist/patients/:id/chat`, uma tela própria com a mesma conversa que o paciente vê (U-29): mensagens dos dois e o feedback que o nutricionista deu no Histórico de IA (N-15) como item da conversa ("Você comentou uma resposta da IA"). O feedback continua sendo dado só na aba Histórico de IA. Envio, edição e exclusão das **próprias** mensagens funcionam como no paciente (U-44), e as mensagens do paciente chegam em tempo real enquanto a tela está aberta. Abrir marca as mensagens do paciente como lidas, sem avisar o paciente. | `patient-chat.component.ts`, `patient-detail.component.ts`, `shared/chat/` → `GET/POST /api/nutritionist/patients/:id/chat...` |
| N-26 | **Novidades por paciente** | Na lista de pacientes, cada paciente com novidade mostra pílulas vermelhas com ícone e número ("99+" acima de 99): `chat` = mensagens dele no chat ainda não lidas; `auto_awesome` = interações dele com a IA feitas depois da última vez que o nutricionista abriu a aba Histórico de IA daquele paciente (todas, se nunca abriu). Só contam os tipos que a aba mostra (sugestão, substituição, equivalência calórica) e só pacientes com vínculo ativo. Na ficha, o rótulo da aba Histórico de IA mostra a mesma pílula de IA, e o badge do botão de chat (N-25) vem da mesma contagem. Abrir a aba carrega a lista e, depois de mostrá-la, marca o histórico como visto, o que tira a pílula da aba e da lista; com a aba aberta, interação nova entra na lista e já conta como vista. Lista e ficha assinam um stream SSE do nutricionista e se atualizam sozinhas quando um paciente usa a IA ou mexe no chat, ou quando o próprio nutricionista lê o chat ou vê o histórico em outra aba do navegador. | `patient-list.component.ts`, `patient-detail.component.ts`, `ai-history-tab.component.ts`, `NotificationPillComponent` → `GET /api/nutritionist/notifications`, `GET .../patients/:id/notifications`, `POST .../patients/:id/ai-history/seen`, `GET /api/nutritionist/stream`; coluna `NutritionistPatient.ai_history_seen_at` |

**Controle de acesso.** Todos os endpoints do perfil validam, antes de qualquer leitura ou
escrita, se o `:id` do paciente pertence ao nutricionista autenticado
(`verifyPatientOwnership`), respondendo `404 Not Found` caso contrário. Essa verificação é
aplicada de forma sistemática em alimentos, substituições, limites de calorias e macronutrientes, anotações das refeições, histórico de IA e consultas.

### 3.3 Prescrição de alimentos e limites de calorias e macros (plano alimentar)

| # | Funcionalidade | Descrição | Onde está implementada |
|---|---|---|---|
| N-06 | **Cadastrar alimento para o paciente** | Nome, refeições (ao menos uma é obrigatória: a última marcada não pode ser desmarcada e a API recusa a lista vazia), peso e macros, com o mesmo botão de estimativa de macros por IA do paciente (U-16) e recálculo dos macros ao mudar o peso (U-36). Cria um `UserFood` com `created_by` = id do nutricionista e uma linha na tabela-ponte `NutritionistPatientFood` ligando nutricionista, paciente e alimento. | `nutritionist-food-form.component.ts` → `POST /api/nutritionist/patients/:id/foods` |
| N-07 | **Editar e remover alimento prescrito** | Edição valida a propriedade pela tabela-ponte. Na tela **Alimentos do paciente**, remover (com confirmação) tira a prescrição inteira: apaga o vínculo e as substituições do alimento (N-24) e, apenas se o alimento não estiver em nenhuma refeição nem vinculado a outro paciente, apaga também o `UserFood`. | `PUT` / `DELETE .../foods/:foodId` |
| N-08 | **Listar e buscar alimentos prescritos** | Listagem por paciente na tela **Alimentos do paciente** (`/nutritionist/patients/:id/foods`, aberta pelo card Alimentos da aba Refeições), ordenada por data de criação decrescente, com as tags de cada alimento e chips que filtram por refeição (seleção múltipla; sem chip, a lista inteira — os sem tag, só os prescritos antes de a refeição virar obrigatória, só aparecem assim), e busca global entre os alimentos do nutricionista, a partir de 3 caracteres, limitada a 5 resultados — permitindo reaproveitar prescrições entre pacientes. | `GET .../foods`, `GET /api/nutritionist/foods/search?q=` |
| N-18 | **Tags de refeição** | Ao prescrever, o nutricionista marca em quais refeições o alimento se encaixa (café, almoço, lanche, jantar). As tags aparecem em cada alimento da tela Alimentos do paciente e filtram a lista pelos chips de refeição (N-08); com um chip só marcado, o formulário de um alimento novo já vem com aquela refeição. Também ordenam a seleção em lote do paciente (U-35), sem restringi-la; o paciente não as vê. | `mat-chip-listbox` em `nutritionist-food-form`; tabela `FoodMealType` |
| N-24 | **Substituições entre alimentos** | Cada alimento da tela Alimentos do paciente tem a seção **Substituições**, com os alimentos ligados a ele em chips. **Adicionar substituição** abre a mesma lista da seleção em lote do paciente (U-35), com busca e sem os botões de - e +, com os outros alimentos do paciente ainda não ligados — os que dividem refeição com ele primeiro. A ligação é de mão dupla: ligar a carne ao peixe põe o peixe nas substituições da carne e a carne nas do peixe ("Substituição adicionada"); o "x" do chip desfaz os dois lados ("Substituição removida"). Só liga alimentos prescritos ao paciente, e vale só para ele — o mesmo alimento, prescrito a outro paciente, não leva a ligação. O paciente troca um pelo outro no diário (U-43). | `PatientFoodsComponent`, `FoodSubstitutesDialogComponent`, `FoodSelectListComponent` → `POST` / `DELETE .../foods/:foodId/substitutes`; tabela `PatientFoodSubstitution` |
| N-20 | **Limite de calorias do dia (derivado)** | O nutricionista não define o limite do dia: ele é a soma dos limites das quatro refeições (N-22) e só existe quando todas têm limite. O backend calcula a soma e a devolve como `dailyCalories`, somente leitura. Ao lado do título "Refeições", a aba mostra "Limite de calorias: 2000 kcal por dia"; enquanto faltar limite em alguma refeição, mostra "Defina o limite das 4 refeições para definir o limite diário - 1800 kcal.", com a soma das refeições que já têm limite (sem nenhuma, a parte " - X kcal" some); até lá o paciente usa a própria estimativa. Quando existe, tem prioridade sobre a estimativa do próprio paciente (`caloriesBurned`) e não é afetado quando ele atualiza peso ou perfil. | `dailyCaloriesFromMeals`, `PatientMealsTabComponent` → `GET /api/nutritionist/patients/:id/goals` |
| N-21 | **Aba Refeições** | Substitui a antiga aba de alimentos. Ao lado do título, o limite de calorias do dia ou, sem ele, o aviso para definir as quatro refeições (N-20). É só a configuração geral do plano. No topo, sempre os quatro cartões de refeição — os mesmos do diário do paciente, mas sem expandir — com o limite de calorias da refeição quando definido ("700 kcal por dia"; sem limite, nada) e os botões de limite e de anotação (N-22, N-23). Abaixo, o cartão **Alimentos do paciente**, que abre a tela dos alimentos prescritos (N-08) — opções para o paciente escolher, não uma refeição montada. Por fim, o cartão **Macronutrientes diários**, opcional, com os valores diários de proteínas, carboidratos e gorduras em gramas (vazio = não definido). O voltar da tela de alimentos retorna a esta aba. | `PatientMealsTabComponent`, `MealCardComponent` |
| N-22 | **Limite de calorias por refeição** | O ícone de alvo (*Limite de calorias*) no cabeçalho de cada cartão abre a janela "Limite de calorias do Almoço" (ou da refeição em questão) para definir ou remover (**Remover limite**) o limite de kcal daquela refeição; o resultado aparece como "Limite salvo" ou "Limite removido". A janela avisa que, com as quatro refeições preenchidas, a soma vira o limite do dia (N-20). Cada salvamento envia o conjunto inteiro de limites; valores fora de 1–10 000 kcal / 1–1 000 g são recusados. | `CalorieGoalDialogComponent` → `PUT /api/nutritionist/patients/:id/goals` |
| N-23 | **Anotações da refeição** | O ícone de nota (*Anotações da refeição*) no cabeçalho de cada cartão abre a janela "Anotações do Almoço" (ou da refeição em questão), com um campo de texto livre para descrever como o paciente deve montar a refeição — por exemplo, "100g de proteína; 60g de arroz ou macarrão; 50g de feijão", uma linha por item. **Salvar** grava só aquela refeição ("Anotação salva") e **Remover anotação** a apaga ("Anotação removida"); o limite é de 2 000 caracteres. Nos cartões que já têm anotação o ícone fica preenchido. Independe do limite de calorias: uma refeição pode ter anotação sem limite e vice-versa. O paciente a vê pelo ícone no diário (U-42). | `MealNoteDialogComponent` → `GET /api/nutritionist/patients/:id/meal-notes`, `PUT .../meal-notes/:mealType` |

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
O feedback aparece no chat dos dois lados (U-29, N-25), onde o paciente pode responder.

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
| Seleção em lote de alimentos já usados | ● | ○ |
| Registro por foto, texto e voz (IA) | ● | ○ |
| Navegação entre dias do diário | ● | ● (somente leitura, do paciente) |
| Estimativa de macros por IA | ● | ● (ao prescrever) |
| Recálculo dos macros ao mudar o peso | ● | ● |
| Substituição de alimento por IA | ● | ○ |
| Melhor alimento entre candidatos (IA) | ● | ○ |
| Equivalência calórica por IA | ● | ○ |
| Dashboard de progresso | ● | ○ |
| Cadastrar alimentos para terceiros | ○ | ● |
| Marcar alimentos com tags de refeição | ○ | ● |
| Definir limites de calorias e macronutrientes | ○ | ● |
| Ver os limites definidos pelo nutricionista | ● | ● |
| Escrever anotações de como montar cada refeição | ○ | ● |
| Ler as anotações das refeições | ● | ● |
| Ligar alimentos como substituições | ○ | ● |
| Trocar um alimento da refeição pela substituição | ● | ○ |
| Convidar / vincular contraparte | ○ | ● |
| Cadastrar a conta do paciente | ○ | ● |
| Desfazer o vínculo | ● | ● |
| Aceitar ou recusar vínculo | ● | ○ |
| Consultar dados de outro usuário | ○ | ● |
| Auditar histórico de IA de terceiros | ○ | ● |
| Registrar e finalizar consultas | ○ | ● |
| Resumo de consulta gerado por IA | ○ | ● |
| Avaliar e comentar interações de IA | ○ | ● |
| Ler o feedback sobre as próprias interações | ● | ○ |
| Chat entre nutricionista e paciente | ● | ● |
| Indicadores de novidades por paciente (chat e uso da IA) | ○ | ● |

● implementado para o perfil  ○ não disponível para o perfil

---

## 5. Delimitação de escopo da versão documentada

Os itens abaixo constam da concepção do produto (ver [`Objetivo.md`](Objetivo.md) e
[`TCC - App Nutricional - Notes.md`](TCC%20-%20App%20Nutricional%20-%20Notes.md)) mas **não
possuem implementação** no código analisado. São registrados aqui exclusivamente para
delimitar com precisão o que o protótipo cobre — e, no artigo, para compor a seção de
trabalhos futuros.

- **Supervisão do registro por foto, texto e voz**: essas interações não ficam no histórico de
  IA e, portanto, não podem ser avaliadas pelo nutricionista (ver U-31 a U-34).
- **Gamificação**: recompensas, metas semanais e compartilhamento em redes sociais.
- **Receitas** geradas por IA a partir da meta calórica e das restrições.
- **Recursos adicionais do chat** (U-29, N-25): anexos (fotos, exames), resposta a uma mensagem
  específica, paginação do histórico e notificação *push* fora da tela do
  chat.
- **Aplicativo Android/iOS** do paciente; a entrega atual é uma SPA web responsiva. A
  arquitetura proposta (Angular + Capacitor sobre o mesmo código) e sua justificativa estão em
  [`arquitetura-alvo.md`](arquitetura-alvo.md).
- **Gravação e transcrição automática** de consultas (o registro da consulta é digitado).
- Armazenamento e **interpretação de exames** laboratoriais.
- **Monetização**: planos, limites de uso da IA por plano, anúncios e pagamentos.
- **Recuperação de senha** e verificação de e-mail.

---

*Documento gerado a partir da análise do código-fonte do repositório. Última revisão: outubro de 2026.*
