# Especificação de Requisitos de Software — Nutritiouz

> **Natureza deste documento.** Especificação de requisitos em formato acadêmico pragmático,
> inspirada na estrutura da ISO/IEC/IEEE 29148 (sucessora da IEEE 830), com identificadores
> rastreáveis (`RF-nn`, `RNF-nn`, `RN-nn`, `RE-nn`). Os requisitos foram **extraídos por
> engenharia reversa do código-fonte**: descrevem o sistema tal como implementado (*as-is*),
> não uma intenção de projeto. Cada requisito aponta o artefato que o realiza, o que permite
> verificação direta.
>
> **Documentos relacionados:** [`funcionalidades-por-perfil.md`](funcionalidades-por-perfil.md) ·
> [`casos-de-uso.md`](casos-de-uso.md) · [`backend-architecture.md`](backend-architecture.md) ·
> [`guidelines-database.md`](guidelines-database.md) · [`guidelines-frontend.md`](guidelines-frontend.md)

---

## 1. Introdução

### 1.1 Propósito

Especificar os requisitos funcionais e não funcionais do **Nutritiouz**, um sistema de apoio
nutricional que combina registro alimentar assistido por Inteligência Artificial generativa
com acompanhamento profissional remoto por nutricionistas. O documento serve simultaneamente
como (a) referência de engenharia para a evolução do software e (b) base metodológica para o
artigo científico que acompanha o Trabalho de Conclusão de Curso.

### 1.2 Escopo do produto

O Nutritiouz permite que um usuário registre sua alimentação diária — manualmente, pela foto
do prato ou por uma descrição digitada ou ditada —, obtenha estimativas
nutricionais e sugestões de substituição alimentar geradas por modelo de linguagem, e
acompanhe a evolução do seu balanço calórico. Paralelamente, permite que um nutricionista
vincule pacientes — por convite aceito ou cadastrando ele mesmo a conta de quem ainda não usa o
app —, prescreva alimentos, registre consultas com resumo
automático e audite as recomendações que a IA forneceu ao paciente.

O diferencial em relação a aplicativos consolidados de contagem calórica é duplo:
**substituição alimentar contextualizada por IA** e **integração nativa com o profissional de
nutrição** — nenhum dos quais é oferecido pelos principais concorrentes de mercado.

### 1.3 Definições, acrônimos e abreviações

| Termo | Definição |
|---|---|
| **Usuário / Paciente** | Pessoa física que registra sua alimentação. Torna-se "paciente" ao aceitar o vínculo com um nutricionista. Os termos designam a mesma entidade (`User`). |
| **Nutricionista** | Profissional registrado com CRN, que acompanha pacientes vinculados. |
| **Refeição** | Agrupamento de alimentos de um usuário em uma data e um tipo (café da manhã, almoço, lanche, jantar). |
| **Alimento** | Item nutricional com nome, peso de referência e macronutrientes (`UserFood`). |
| **Macronutrientes** | Calorias, proteínas, carboidratos e gorduras. |
| **Meta calórica** | Gasto energético diário estimado, usado como referência de consumo (`caloriesBurned`). |
| **Limite de calorias** | Valor em kcal que o nutricionista define para cada refeição do paciente. O limite do dia não é definido diretamente: é a soma dos limites das quatro refeições e só existe quando todas têm limite; nesse caso substitui a meta calórica estimada como referência de consumo (RN-40, RN-44). |
| **Anotação da refeição** | Texto livre do nutricionista sobre como o paciente deve montar uma refeição (ex.: "100g de proteína; 60g de arroz ou macarrão; 50g de feijão"), no máximo uma por refeição e independente do limite de calorias (RN-46). |
| **Substituição definida pelo nutricionista** | Ligação de mão dupla entre dois alimentos prescritos ao mesmo paciente (ex.: carne e peixe), que o paciente pode trocar entre si na refeição. Vale só para aquele paciente (RN-47). Não confundir com a substituição sugerida pela IA (RF-24). |
| **Vínculo** | Relação nutricionista–paciente, criada por aceite de convite ou quando o próprio nutricionista cadastra a conta do paciente (RN-29). |
| **Consulta** | Registro clínico-nutricional de um atendimento (`Consultation`). |
| **Prompt** | Instrução textual enviada ao modelo de linguagem. |
| **CRN** | Conselho Regional de Nutricionistas — registro profissional. |
| **JWT** | *JSON Web Token*, formato de token de autenticação. |
| **SPA** | *Single Page Application*. |
| **TACO / USDA** | Tabelas de composição de alimentos brasileira e norte-americana, citadas nos *prompts* como fontes de referência. |
| **TMB** | Taxa Metabólica Basal. |

### 1.4 Convenções de identificação

| Prefixo | Significado |
|---|---|
| `RF-nn` | Requisito Funcional |
| `RNF-nn` | Requisito Não Funcional |
| `RN-nn` | Regra de Negócio |
| `RE-nn` | Restrição de projeto ou implementação |

Prioridade: **E** = essencial, **I** = importante, **D** = desejável.

Os requisitos implementados são numerados em sequência, na ordem das seções: **RF-01 a RF-88**
(seção 3) e **RNF-01 a RNF-52** (seção 5), de modo que cada seção ocupa uma faixa contínua. As
propostas ainda não implementadas de [`arquitetura-alvo.md`](arquitetura-alvo.md) continuam a
numeração: **RF-89 a RF-104** e **RNF-53 a RNF-77**. A numeração foi revista em 12/2026; antes,
os números das propostas ficavam reservados no meio da sequência e os requisitos implementados
depois delas tinham saltos (até RF-105 e RNF-77). A correspondência com os identificadores
antigos está no Apêndice A.

---

## 2. Descrição geral

### 2.1 Perspectiva do produto

O sistema é composto por três elementos executáveis e um serviço externo:

1. **Frontend** — SPA Angular 21 com componentes *standalone*, Angular Material e Tailwind CSS 4.
2. **Backend** — API REST em Go 1.23 (Gin + GORM), organizada em camadas
   (`router` → `middleware` → `handler` → `validators`/`schemas` → banco).
3. **Banco de dados** — MySQL 8, com 19 tabelas e integridade referencial declarada.
4. **Serviço externo de IA** — APIs de *chat completions* (texto e imagem) e de transcrição de
   áudio da OpenAI, acessadas exclusivamente pelo backend, de modo que a chave de API nunca
   transita pelo cliente.

Toda a comunicação cliente–servidor ocorre sob o prefixo `/api`.

### 2.2 Funções principais do produto

| Bloco funcional | Perfil atendido |
|---|---|
| Gestão de conta e perfil nutricional | Ambos |
| Registro alimentar diário | Usuário / Paciente |
| Assistência nutricional por IA (4 recursos) | Usuário / Paciente |
| Registro alimentar por foto, texto e voz, com revisão antes de gravar | Usuário / Paciente |
| Acompanhamento de progresso calórico | Usuário / Paciente |
| Vínculo nutricionista–paciente por convite ou cadastro pelo nutricionista | Ambos |
| Prescrição de alimentos e das substituições entre eles, limites de calorias por refeição (cuja soma forma o limite do dia), valores diários de macronutrientes e anotações de como montar cada refeição | Nutricionista |
| Registro e finalização de consultas com resumo por IA | Nutricionista |
| Auditoria do histórico de IA do paciente | Nutricionista |
| Chat entre nutricionista e paciente, com o feedback sobre a IA na conversa | Ambos |

### 2.3 Classes de usuário e características

| Classe | Perfil técnico | Frequência de uso | Plataforma predominante |
|---|---|---|---|
| Usuário / Paciente | Leigo em nutrição e em tecnologia; a simplicidade da interface é requisito central | Diária (várias vezes ao dia) | Mobile (SPA responsiva) |
| Nutricionista | Profissional com CRN; familiaridade com terminologia clínica | Episódica (por consulta) | Desktop / web |

### 2.4 Ambiente operacional

- **Cliente:** navegadores modernos com suporte a *ES2022*; layout responsivo *mobile-first*.
  O ditado depende de `getUserMedia` e `MediaRecorder`, disponíveis apenas em contexto seguro
  (HTTPS ou `localhost`); a câmera é aberta pelo atributo `capture` do campo de arquivo.
- **Servidor:** binário Go escutando na porta `8080` (configurável por `PORT`).
- **Banco:** MySQL 8, provisionado em desenvolvimento via `docker-compose`.
- **Localidade:** `pt-BR`; horário de referência do servidor em UTC−3.

### 2.5 Premissas e dependências

- O sistema **depende de disponibilidade da API da OpenAI** para os recursos de IA. Sua
  indisponibilidade degrada funcionalidades, mas não impede o registro alimentar manual nem a
  finalização de consultas (ver RNF-10).
- Os valores nutricionais retornados pela IA são **estimativas**; o sistema não mantém base
  própria de composição de alimentos.
- O convite a paciente pressupõe que o destinatário **já possua conta** no sistema; não há
  envio de e-mail transacional.

---

## 3. Requisitos Funcionais

### 3.1 Autenticação, conta e perfil

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-01** | O sistema deve permitir o cadastro de um usuário com nome, e-mail, senha, altura, peso, gênero, data de nascimento, nível de atividade física, objetivo, tipo de dieta, meta calórica e alergias, coletados em formulário de três etapas. | E | `CreateUserHandler`, `register.component.ts` |
| **RF-02** | O sistema deve calcular automaticamente a meta calórica diária a partir de peso, altura, idade, gênero e nível de atividade, apresentando o valor em campo não editável durante o cadastro. | E | `UserDataCalculatorService` |
| **RF-03** | O sistema deve permitir o cadastro de um nutricionista com nome, e-mail, senha, telefone e CRN. | E | `CreateNutritionistHandler` |
| **RF-04** | O sistema deve autenticar usuários e nutricionistas por e-mail e senha, em endpoints distintos, emitindo um token de sessão que identifique o papel do autenticado. | E | `LoginHandler`, `NutritionistLoginHandler` |
| **RF-05** | O sistema deve encerrar a sessão sob solicitação, invalidando o cookie de autenticação. | E | `LogoutHandler` |
| **RF-06** | O sistema deve expor um endpoint de contexto de sessão que retorne o principal autenticado, seu papel e a data corrente do servidor, funcionando também para requisições anônimas. | E | `ShowSessionInfoHandler`, `middleware.Auth` |
| **RF-07** | O sistema deve restaurar o contexto de sessão na inicialização da aplicação cliente, antes da ativação de qualquer rota. | E | `AppComponent`, `createAppGuard` |
| **RF-08** | O sistema deve permitir ao usuário visualizar e editar seus dados pessoais e nutricionais, sendo a alteração de senha opcional. | E | `UpdateUserHandler` |
| **RF-09** | O sistema deve permitir ao usuário excluir sua própria conta, removendo em cascata os dados dependentes. | I | `DeleteUserHandler` |
| **RF-10** | O sistema deve impedir o acesso de um perfil às rotas do outro, redirecionando o nutricionista autenticado para sua área e o usuário não autorizado para a tela de login. | E | `authGuard`, `nutritionistGuard`, `RequireNutritionistAuth` |

### 3.2 Registro alimentar

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-11** | O sistema deve permitir o registro de um alimento em uma das quatro refeições do dia (café da manhã, almoço, lanche, jantar), informando nome, peso, quantidade e macronutrientes. | E | `SaveMealFoodHandler` |
| **RF-12** | O sistema deve criar a refeição do dia sob demanda, no primeiro registro de alimento daquele tipo e data, e reaproveitá-la nos registros seguintes. | E | `SaveMealFoodHandler` |
| **RF-13** | O sistema deve listar as refeições de uma data, com os alimentos de cada uma e suas quantidades, ordenadas por tipo de refeição. | E | `ListMealsHandler` |
| **RF-14** | O sistema deve oferecer autocompletar de alimentos a partir de três caracteres, combinando os alimentos já criados pelo usuário e os alimentos prescritos por seu nutricionista, sinalizando a origem destes últimos e exibindo uma única sugestão por nome de alimento (RN-31). | I | `SearchUserFoodHandler`, `food-search.go` |
| **RF-15** | O sistema deve permitir a edição de um alimento já registrado em uma refeição. | I | `SaveMealFoodHandler` |
| **RF-16** | O sistema deve permitir a remoção de um alimento de uma refeição. | E | `RemoveFoodFromMealHandler` |
| **RF-17** | O sistema deve permitir a navegação entre datas do diário, carregando as refeições da data selecionada. | E | `user-day.component.ts`, `DatapickerChipComponent` |
| **RF-18** | O sistema deve calcular e exibir, de forma reativa, os totais diários de calorias, proteínas, carboidratos e gorduras, ponderados pela quantidade de cada alimento. | E | `UserMealStore` |
| **RF-19** | O sistema deve listar o catálogo completo de alimentos já cadastrados do usuário — os que ele já registrou em alguma refeição e os prescritos por seu nutricionista, sinalizando a origem destes últimos — ordenado por nome. | I | `ListUserFoodsHandler` |
| **RF-20** | O sistema deve permitir selecionar vários alimentos já cadastrados e registrá-los em uma refeição numa única operação, com quantidade individual por alimento, substituindo a quantidade dos que já estiverem na refeição. | I | `SaveMealFoodsBatchHandler` |
| **RF-21** | Ao alterar o peso de um alimento escolhido no formulário de registro, o sistema deve recalcular proporcionalmente os macronutrientes a partir da porção de origem. | I | `PortionScaler` (`shared/portion-scaler.ts`), `user-meal-form.component.ts`, `food-edit-dialog.component.ts`, `nutritionist-food-form.component.ts` |
| **RF-22** | O sistema deve oferecer ao paciente, no diário e dentro da janela de edição, um botão de substituir em cada alimento da refeição que tenha substituições definidas pelo nutricionista (RF-61); o botão abre uma janela com os cartões dos alimentos substitutos, já com as porções do alimento que sai, e ao confirmar um deles o sistema troca o alimento na refeição (RN-48). | I | `FoodCardComponent`, `FoodSubstituteDialogComponent`, `UserGoalsService.getMyFoodSubstitutes`, `ListMyFoodSubstitutesHandler`, `SubstituteMealFoodHandler` |

### 3.3 Assistência por Inteligência Artificial

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-23** | O sistema deve estimar, por meio de IA, os macronutrientes de um alimento a partir de seu nome e peso, preenchendo automaticamente o formulário de registro — do paciente e também o de prescrição do nutricionista — sem impedir a edição manual posterior dos valores. | E | `GetFoodMacroHandler`, `user-meal-form`, `nutritionist-food-form` |
| **RF-24** | O sistema deve sugerir, por meio de IA, exatamente três substituições para um alimento informado, mantendo equivalência calórica e retornando nome, peso, macronutrientes e justificativa individual de cada opção, além de uma explicação geral. | E | `ReplaceFoodHandler` |
| **RF-25** | O sistema deve aceitar um motivo textual opcional para a substituição e considerá-lo na recomendação, de modo que o alimento rejeitado e seus congêneres não sejam sugeridos. | I | `ReplaceFoodRequest.Reason`, *prompt* `userFoodReplaceV2` |
| **RF-26** | O sistema deve selecionar, por meio de IA, o alimento mais adequado ao objetivo do usuário dentre uma lista de dois a dez candidatos por ele informados, restrito estritamente a essa lista. | E | `SuggestFoodHandler` |
| **RF-27** | O sistema deve calcular, por meio de IA, a quantidade em gramas de um alimento-alvo com equivalência calórica a um alimento de origem, retornando também os macronutrientes resultantes. | E | `CalorieEquivHandler` |
| **RF-28** | O sistema deve compor o contexto enviado à IA com o perfil nutricional do usuário — idade, peso, altura, gênero, nível de atividade, objetivo, meta calórica, alergias e país. | E | `buildUserProfile` |
| **RF-29** | O sistema deve permitir que qualquer resultado gerado pela IA seja aproveitado como entrada do formulário de registro alimentar, em um único passo de confirmação. | I | `FoodAiResultDialogComponent`, `openFoodDialog` |
| **RF-30** | O sistema deve persistir o histórico das interações de substituição, sugestão e equivalência calórica, armazenando a requisição, o contexto do usuário enviado ao modelo e a resposta obtida. | E | `saveAIHistory`, tabela `UserAiHistory` |
| **RF-31** | O sistema deve rejeitar respostas da IA que não constituam JSON válido, retornando erro ao cliente em vez de propagar conteúdo malformado. | E | `json.Unmarshal` nos *handlers* de IA |
| **RF-32** | O sistema deve reexecutar automaticamente as chamadas à IA que falharem por indisponibilidade ou limite de taxa, até três tentativas com espera crescente, abortando de imediato em erros definitivos. | I | `ai.Retry`, `APIError.Retryable` |

### 3.4 Acompanhamento de progresso

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-33** | O sistema deve apresentar o consumo calórico diário do usuário em janelas de 7 ou 30 dias, comparado à sua meta calórica. | E | `UserDashboardComponent`, `ListMealRangeHandler` |
| **RF-34** | O sistema deve agregar os totais diários de macronutrientes no banco de dados, e não no cliente, retornando uma linha por dia com registro. | I | consulta SQL de `ListMealRangeHandler` |
| **RF-35** | O sistema deve preencher com zero os dias sem registro dentro da janela consultada, preservando a continuidade da série temporal. | I | `UserDashboardComponent.days` |
| **RF-36** | O sistema deve apresentar indicadores agregados do período: total e média de calorias, totais de macronutrientes e saldo calórico médio diário, calculando a média apenas sobre os dias efetivamente registrados. | I | `UserDashboardComponent` |
| **RF-37** | O sistema deve destacar visualmente os dias em que o consumo ultrapassou a meta calórica. | D | `chartData` |
| **RF-38** | O sistema deve destacar, no anel de calorias do dia, o consumo que ultrapassa a meta calórica: o anel completo é sobreposto por uma segunda volta vermelha, a partir do topo, proporcional ao excesso (até o dobro da meta). | I | `CustomSpinnerComponent.overflowPercentage` |
| **RF-39** | O sistema deve registrar o histórico de peso do paciente: o peso do cadastro abre o histórico e as alterações de peso feitas pelo paciente, no perfil ou no próprio histórico, geram registros com uma casa decimal, no máximo um por dia; salvar o mesmo peso não gera registro (RN-39). | E | `applyUserUpdate`, `applyWeightUpdate`, `saveDailyWeight`, tabela `UserWeightHistory` |
| **RF-40** | O sistema deve apresentar ao paciente o histórico de peso — peso atual, peso inicial, variação desde o início colorida conforme o objetivo, gráfico da evolução e a lista de registros com a variação entre eles — e permitir atualizar o peso ali mesmo, numa janela que mostra a meta calórica recalculada, sem passar pela edição do perfil. | I | `UserWeightHistoryComponent`, `WeightUpdateDialogComponent`, `ListMyWeightHistoryHandler`, `UpdateMyWeightHandler` |
| **RF-41** | O sistema deve apresentar ao paciente, no diário, os valores definidos pelo nutricionista: o limite de calorias do dia (soma dos limites das quatro refeições, RN-44) como teto do anel de calorias, os valores diários de macronutrientes ao lado do consumido ("Xg / Yg") e o limite de calorias de cada refeição no cartão da refeição ("X / Y kcal", em vermelho quando passa do limite em mais de 50 kcal), exibindo o cartão da refeição com limite mesmo sem nada registrado. Valores não definidos não são exibidos (RN-41). | E | `UserDayComponent`, `NutrientItemComponent`, `MealCardComponent`, `UserGoalsService`, `GetMyGoalsHandler` |
| **RF-42** | O sistema deve indicar ao paciente, no diário, com um ícone no cartão da refeição, as refeições para as quais o nutricionista deixou anotação (RF-60) — em qualquer dia, inclusive fora da janela de edição, e exibindo o cartão mesmo sem nada registrado — e mostrar o texto, somente leitura e com as quebras de linha, ao tocar no ícone. Refeição sem anotação não tem ícone (RN-46). | I | `UserDayComponent`, `MealNoteViewDialogComponent`, `UserGoalsService.getMyMealNotes`, `ListMyMealNotesHandler` |
| **RF-43** | O sistema deve usar o limite de calorias do dia — a soma dos limites das quatro refeições, quando todas têm limite (RN-44) — no dashboard do paciente (indicador "Limite 2000 kcal" e linha tracejada "Limite"; sem limite, ambos usam a meta calórica estimada pelo paciente) e no histórico de refeições visto pelo nutricionista (RN-40). | I | `UserDashboardComponent`, `PatientMealHistoryComponent` |

### 3.5 Vínculo nutricionista–paciente

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-44** | O sistema deve permitir ao nutricionista convidar um usuário existente informando seu e-mail. | E | `SendInviteHandler` |
| **RF-45** | O sistema deve apresentar ao usuário, na inicialização da aplicação, os convites pendentes que lhe foram dirigidos, um a um. | E | `InviteNotificationService`, `GetPendingInvitesHandler` |
| **RF-46** | O sistema deve permitir ao usuário aceitar ou recusar cada convite, criando o vínculo apenas no caso de aceite. | E | `RespondInviteHandler` |
| **RF-47** | O sistema deve tornar os alimentos prescritos pelo nutricionista disponíveis na busca de alimentos do paciente vinculado. | I | `SearchUserFoodHandler` |
| **RF-48** | O sistema deve permitir ao nutricionista cadastrar a conta de um paciente novo, com os mesmos dados do auto-cadastro, criando conta e vínculo em uma única operação e dispensando o convite. | E | `CreatePatientHandler`, `RegisterComponent` (rota `/nutritionist/patients/new`) |
| **RF-49** | O sistema deve permitir o desfazimento do vínculo a qualquer momento pelos dois lados: pelo paciente, no seu perfil, e pelo nutricionista, na lista de pacientes. | E | `UnlinkNutritionistHandler`, `RemovePatientHandler` |

### 3.6 Gestão de pacientes (nutricionista)

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-50** | O sistema deve listar ao nutricionista todos os seus pacientes vinculados. | E | `ListPatientsHandler` |
| **RF-51** | O sistema deve apresentar a ficha de um paciente com seus dados pessoais e nutricionais. | E | `GetPatientHandler` |
| **RF-52** | O sistema deve permitir ao nutricionista cadastrar, editar, listar e remover alimentos prescritos a um paciente específico. | E | `CreatePatientFoodHandler`, `UpdatePatientFoodHandler`, `ListPatientFoodsHandler`, `DeletePatientFoodHandler` |
| **RF-53** | O sistema deve exigir que o nutricionista marque cada alimento prescrito com ao menos uma das refeições em que ele se encaixa (café da manhã, almoço, lanche, jantar); as marcações aparecem em cada alimento da tela de alimentos do paciente e filtram essa lista por refeição (RF-59, RN-45). | I | `validatePrescribedMealTypes`, `replaceFoodMealTypes`, `attachMealTypes`, tabela `FoodMealType` |
| **RF-54** | O sistema deve permitir ao nutricionista consultar, em modo somente leitura e dia a dia, as refeições registradas pelo paciente, com os totais de calorias e macronutrientes e a meta calórica do paciente. | E | `ListPatientMealsHandler`, `PatientMealHistoryComponent` |
| **RF-55** | O sistema deve permitir ao nutricionista buscar entre todos os alimentos que já prescreveu, a fim de reaproveitá-los. | D | `SearchNutritionistFoodsHandler` |
| **RF-56** | O sistema deve apresentar ao nutricionista o histórico das interações do paciente com os recursos de IA, normalizado em um formato único independentemente do tipo de recurso originalmente utilizado. | E | `ListPatientAiHistoryHandler`, `mapAiHistoryRow` |
| **RF-57** | O sistema deve calcular o limite de calorias do dia do paciente como a soma dos limites de calorias das quatro refeições (RF-59), apenas quando todas têm limite, distinto da meta calórica estimada pelo próprio paciente, e mostrá-lo ao nutricionista no cabeçalho da aba Refeições da ficha do paciente ("Limite de calorias: 2000 kcal por dia"); enquanto faltar limite em alguma refeição, não há limite do dia — o paciente usa a própria estimativa — e o cabeçalho pede que as quatro refeições sejam definidas, mostrando quanto as refeições com limite já somam (RN-40, RN-44). | E | `dailyCaloriesFromMeals`, `PatientMealsTabComponent`, `GetPatientGoalsHandler`, tabela `PatientMealCalorieGoal` |
| **RF-58** | O sistema deve permitir ao nutricionista definir valores diários de macronutrientes — proteínas, carboidratos e gorduras, em gramas —, cada um opcional (RN-41). | I | `PatientMealsTabComponent.saveMacros`, `UpdatePatientGoalsHandler`, tabela `PatientNutritionGoal` |
| **RF-59** | O sistema deve apresentar ao nutricionista, na aba Refeições da ficha do paciente, sempre os quatro cartões de refeição (café da manhã, almoço, lanche, jantar), sem expandir, com o limite de calorias da refeição quando definido ("700 kcal por dia"), e permitir em cada cartão definir ou remover o limite de calorias da refeição — a soma dos quatro limites forma o limite do dia (RF-57). Os alimentos prescritos (opções para o paciente, sem somar calorias) ficam numa tela própria, aberta por um cartão **Alimentos do paciente** na mesma aba: a lista inteira com as marcações de refeição de cada alimento, filtro por refeição em chips de seleção múltipla e inclusão já marcada com a refeição quando o filtro está em uma só (RN-43). Ao voltar dessa tela, a ficha reabre na aba Refeições. | E | `PatientMealsTabComponent`, `PatientFoodsComponent`, `MealCardComponent`, `CalorieGoalDialogComponent`, tabela `PatientMealCalorieGoal` |
| **RF-60** | O sistema deve permitir ao nutricionista, em cada cartão da aba Refeições, escrever, alterar ou remover uma anotação em texto livre sobre como o paciente deve montar aquela refeição (ex.: "100g de proteína; 60g de arroz ou macarrão; 50g de feijão"), independente do limite de calorias; o botão da anotação fica destacado nos cartões que já têm uma (RN-46). | I | `PatientMealsTabComponent.openMealNoteDialog`, `MealNoteDialogComponent`, `UpdatePatientMealNoteHandler`, tabela `PatientMealNote` |
| **RF-61** | O sistema deve permitir ao nutricionista, em cada alimento da tela de alimentos do paciente, ligar um ou mais outros alimentos prescritos ao mesmo paciente como substituições, por uma janela igual à seleção em lote do paciente (RF-20) sem os botões de quantidade; o alimento mostra as substituições ligadas, e cada uma pode ser removida dali (RN-47). | I | `PatientFoodsComponent`, `FoodSubstitutesDialogComponent`, `FoodSelectListComponent`, `AddPatientFoodSubstitutesHandler`, `RemovePatientFoodSubstituteHandler`, tabela `PatientFoodSubstitution` |

### 3.7 Consultas

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-62** | O sistema deve permitir ao nutricionista registrar uma consulta com título, anotações, observações, próximos passos, peso, medidas corporais e data. | E | `CreateConsultationHandler` |
| **RF-63** | O sistema deve permitir a edição de uma consulta enquanto ela estiver em andamento. | E | `UpdateConsultationHandler` |
| **RF-64** | O sistema deve permitir a finalização de uma consulta, aceitando alterações enviadas junto com a finalização. | E | `FinalizeConsultationHandler` |
| **RF-65** | O sistema deve gerar, por meio de IA, um resumo clínico-nutricional no momento da finalização da consulta, destinado ao nutricionista. | E | `generateConsultationSummary` |
| **RF-66** | O sistema deve encadear o resumo da última consulta finalizada como contexto da geração do resumo atual, destacando a evolução do paciente; na ausência de consulta anterior, o resumo deve tratar o atendimento como primeira consulta. | E | `generateConsultationSummary`, *prompt* `userConsultationSummary` |
| **RF-67** | O sistema deve concluir a finalização da consulta mesmo quando a geração do resumo falhar, informando a ocorrência ao nutricionista. | E | `generateConsultationSummary`, `consultation-detail.component.ts` |
| **RF-68** | O sistema deve listar o histórico de consultas de um paciente em projeção reduzida, indicando quais possuem resumo gerado. | I | `ListPatientConsultationsHandler`, `ConsultationListItem` |
| **RF-69** | O sistema deve exibir, na ficha do paciente, o resumo da última consulta finalizada, ou um estado vazio quando não houver nenhuma. | I | `GetLatestConsultationSummaryHandler` |

### 3.8 Feedback do nutricionista sobre as interações com a IA

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-70** | O sistema deve permitir ao nutricionista avaliar cada interação do paciente com a IA como concordância ou discordância, comentá-la em texto livre, ou ambos. | E | `UpsertAiHistoryFeedbackHandler`, `AiFeedbackControlsComponent` |
| **RF-71** | O sistema deve manter no máximo um feedback por nutricionista e interação, atualizando o existente em vez de criar um segundo. | E | `upsertAiFeedback`, índice `unique_feedback_per_interaction` |
| **RF-72** | O sistema deve permitir ao nutricionista editar e remover o próprio feedback, devolvendo a interação ao estado sem avaliação e sem comentário. | E | `upsertAiFeedback`, `DeleteAiHistoryFeedbackHandler` |
| **RF-73** | O sistema deve sinalizar ao paciente a existência de mensagens do nutricionista ou de feedback não lidos por meio de indicador visual no ícone de chat da barra superior, exibido somente quando houver nutricionista vinculado. | E | `GetMyChatUnreadHandler`, `ChatNotificationService` |
| **RF-74** | O sistema deve apresentar ao paciente, no chat com o nutricionista (seção 3.10) e em ordem cronológica crescente, as interações com a IA que receberam feedback, acompanhadas da avaliação, do comentário quando houver e da data, intercaladas com as mensagens. Antes do chat, era uma tela própria, somente leitura. | E | `ListMyChatHandler`, `NutritionistChatComponent`, `ChatThreadComponent` |
| **RF-75** | O sistema deve marcar como lido, em lote e numa única operação, todo o feedback pendente e todas as mensagens do nutricionista ainda não lidas ao abrir o chat. | E | `markChatRead`, `markPatientFeedbackReadOn` |

### 3.9 Registro alimentar por foto, texto e voz

Os três modos são acionados pelo botão flutuante de IA da tela do dia e convergem para a mesma
revisão (RF-79): a IA propõe os alimentos, o usuário decide o que é gravado.

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-76** | O sistema deve identificar, por modelo de linguagem com visão, os alimentos presentes na foto de um prato — tirada pela câmera traseira ou escolhida na galeria —, estimando para cada um nome, peso e macronutrientes. | I | `FoodPhotoHandler`, `UserDayComponent.onPhotoSelected` |
| **RF-77** | O sistema deve extrair, por modelo de linguagem, os alimentos de uma descrição livre da refeição (por exemplo, *"almocei arroz, feijão e um filé de frango"*), devolvendo-os no mesmo formato do registro por foto. | I | `FoodTextHandler`, `FoodTextDialogComponent` |
| **RF-78** | O sistema deve permitir ditar a descrição: gravar o áudio do microfone, transcrevê-lo e acrescentar o texto ao campo de descrição, onde ele pode ser corrigido antes do envio. | I | `FoodTranscribeHandler`, `AudioRecorderService` |
| **RF-79** | O sistema deve apresentar, antes de qualquer gravação, uma revisão com a origem (a foto ou a descrição) e os alimentos identificados, na qual o usuário escolhe a refeição de destino, ajusta ou remove itens e confirma tudo em uma única operação; descartar a revisão não grava nada. | E | `FoodBatchResultDialogComponent` |
| **RF-80** | O sistema deve gravar em lote, numa refeição, alimentos ainda não cadastrados (nome, peso e macronutrientes), reaproveitando a porção idêntica já existente (RN-32) e somando a quantidade quando o alimento já estiver na refeição. | I | `SaveNewMealFoodsHandler` |

### 3.10 Chat entre nutricionista e paciente

A tela de feedback do paciente evoluiu para uma conversa entre os dois lados do vínculo. O
feedback sobre a IA continua sendo dado na aba Histórico de IA (RF-70 a RF-72) e aparece como
item da conversa.

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-81** | O sistema deve permitir ao paciente e ao nutricionista vinculados trocar mensagens de texto livre numa conversa única do par, exibida em ordem cronológica com separadores de dia ("Hoje", "Ontem" ou a data) e um separador "Novas" antes do primeiro item não lido. Não há anexos, respostas a uma mensagem específica nem paginação (RN-49, RN-50). | I | `SendMyChatMessageHandler`, `SendPatientChatMessageHandler`, `ChatThreadComponent`, tabela `ChatMessage` |
| **RF-82** | O sistema deve permitir a cada lado editar e excluir apenas as próprias mensagens, pelo menu da mensagem e, na exclusão, com confirmação; a mensagem editada exibe a marca "editada" e a excluída some para os dois lados (RN-51). | I | `UpdateMyChatMessageHandler`, `DeleteMyChatMessageHandler`, `UpdatePatientChatMessageHandler`, `DeletePatientChatMessageHandler`, `ChatThreadComponent` |
| **RF-83** | O sistema deve oferecer ao nutricionista, na ficha do paciente, um botão de chat ao lado do nome, com a contagem de mensagens do paciente ainda não lidas, que abre o chat com aquele paciente numa tela própria; abri-la marca essas mensagens como lidas. | I | `PatientDetailComponent`, `PatientChatComponent`, `GetPatientNotificationsHandler`, `MarkPatientChatReadHandler` |
| **RF-84** | O sistema deve exibir, no chat dos dois lados, cada feedback do nutricionista sobre uma interação com a IA como item da conversa — com a solicitação, a resposta da IA, a avaliação e o comentário —, posicionado pela data da última edição do feedback. | I | `listChatTimeline`, `AiInteractionCardComponent` |
| **RF-85** | O sistema deve atualizar o chat aberto em tempo real, sem recarregar a página, quando o outro lado envia, edita ou exclui uma mensagem, quando o feedback sobre a IA é gravado ou removido e quando o vínculo é desfeito (RNF-18). | I | `StreamMyChatHandler`, `StreamPatientChatHandler`, `chat.Hub`, `chatStream` |

### 3.11 Notificações do nutricionista

| ID | Requisito | Prior. | Realizado por |
|---|---|:---:|---|
| **RF-86** | O sistema deve indicar ao nutricionista, na lista de pacientes, em cada paciente com novidade, a quantidade de mensagens do paciente no chat ainda não lidas e a quantidade de interações do paciente com a IA ainda não vistas, em indicadores separados com ícone e número ("99+" acima de 99); paciente sem novidade não mostra indicador (RN-52). | I | `PatientListComponent`, `NotificationPillComponent`, `ListNutritionistNotificationsHandler` |
| **RF-87** | O sistema deve indicar, na ficha do paciente, no rótulo da aba Histórico de IA, a quantidade de interações com a IA ainda não vistas, e considerá-las vistas quando a aba termina de carregar a lista, zerando o indicador ali e na lista de pacientes (RN-52). | I | `PatientDetailComponent`, `AiHistoryTabComponent`, `GetPatientNotificationsHandler`, `MarkPatientAiHistorySeenHandler` |
| **RF-88** | O sistema deve atualizar os indicadores da lista de pacientes, do botão de chat e da aba Histórico de IA em tempo real, sem recarregar a página, quando o paciente usa a IA ou envia, edita ou exclui uma mensagem, e quando o próprio nutricionista lê o chat ou vê o histórico em outra aba; com a aba Histórico de IA aberta, a interação nova entra na lista e já conta como vista (RNF-18). | I | `StreamNutritionistHandler`, `notifyPatientActivity`, `publishChatChange`, `chatStream` |

---

## 4. Regras de Negócio

| ID | Regra | Onde é aplicada |
|---|---|---|
| **RN-01** | A senha deve ter no mínimo 6 caracteres, tanto para usuários quanto para nutricionistas. | `SaveUserRequest.Validate`, `SaveNutritionistRequest.Validate` |
| **RN-02** | O e-mail é único entre usuários; para nutricionistas, é verificado contra as bases de nutricionistas **e** de usuários. O CRN é único. | `CreateUserHandler`, `CreateNutritionistHandler`, restrições `UNIQUE` |
| **RN-03** | A idade mínima para cadastro é de 14 anos, imposta pela data máxima do seletor de nascimento. | `RegisterComponent.maxDate` |
| **RN-04** | O país do usuário é fixado em `"Brasil"` no cadastro e na atualização, independentemente do valor recebido. | `CreateUserHandler`, `UpdateUserHandler` |
| **RN-05** | Existe no máximo **uma** refeição por combinação de usuário, data e tipo de refeição. | `UNIQUE KEY unique_user_day_type` |
| **RN-06** | A quantidade de um alimento em uma refeição deve ser maior que zero, e o tipo de refeição deve estar entre 1 e 4. No registro em lote a quantidade também tem teto de 999 e o lote, de 50 itens. | `SaveMealFoodHandler`, `saveMealFoodsBatch` |
| **RN-07** | Um usuário não possui dois alimentos com o mesmo nome (comparação sem distinção de maiúsculas) e o mesmo peso: a tentativa de criar um igual reaproveita o existente, sem erro (RN-32). | `addPortionToMeal`, `findOrCreateNewFood` |
| **RN-08** | Um alimento só é alterado no lugar quando seu único uso é a própria refeição em edição. Em qualquer outro caso — usado em outras refeições ou prescrito pelo nutricionista — a alteração gera uma **nova** porção, que substitui a original naquela refeição, preservando o histórico das demais. | `saveMealFood` (`replacedFoodId` na resposta) |
| **RN-09** | Um alimento só é excluído fisicamente quando não estiver referenciado por nenhuma refeição **nem** vinculado a nenhum paciente por um nutricionista. | `RemoveFoodFromMealHandler`, `DeletePatientFoodHandler` |
| **RN-10** | O diário só é editável para a data corrente e a imediatamente anterior; datas mais antigas são somente-leitura. | `UserDayComponent.isEditableDate` |
| **RN-11** | O convite só pode ser dirigido a um e-mail correspondente a uma conta de usuário existente. | `SendInviteHandler` |
| **RN-12** | Não pode haver mais de um convite pendente do mesmo nutricionista para o mesmo e-mail, nem convite para quem já é seu paciente. | `SendInviteHandler` |
| **RN-13** | Pela via do convite, o vínculo nutricionista–paciente só é criado mediante **aceite explícito** do usuário convidado. A exceção é a conta criada pelo próprio nutricionista (RN-29). | `RespondInviteHandler` |
| **RN-14** | Um nutricionista só acessa dados de pacientes a ele vinculados; a verificação precede toda leitura ou escrita e responde "não encontrado" em caso de violação. | `verifyPatientOwnership` e verificações equivalentes |
| **RN-15** | Uma consulta finalizada é imutável: novas edições ou nova finalização retornam conflito. | `UpdateConsultationHandler`, `FinalizeConsultationHandler` |
| **RN-16** | O resumo de uma consulta é gerado uma única vez, no ato da finalização, e encadeia o resumo da consulta finalizada imediatamente anterior. | `generateConsultationSummary` |
| **RN-17** | A IA não deve emitir diagnóstico médico, não deve substituir o nutricionista, não deve prescrever dietas clínicas, deve respeitar alergias e restrições declaradas, não deve inventar valores nutricionais e deve declarar explicitamente quando os dados forem insuficientes para uma sugestão segura. | *prompt* de sistema em `ai/prompt.go` |
| **RN-18** | A IA não deve repetir, na resposta, os dados pessoais do usuário utilizados como contexto (idade, peso, altura, gênero, país e nível de atividade). | *prompts* `userFoodReplaceV2`, `userFoodSuggestion` |
| **RN-19** | O sistema opera com data de referência do servidor deslocada em −3 horas (horário de Brasília). | `services.GetCurrentTime`, *handlers* de refeição e sessão |
| **RN-20** | A meta calórica é obtida pela equação de Mifflin-St Jeor — `10·peso + 6,25·altura − 5·idade + 5` (masculino) ou `− 161` (feminino) — multiplicada por 1,25, 1,35 ou 1,50 conforme o nível de atividade. | `UserDataCalculatorService.calculateDailyCalories` |
| **RN-21** | *Removida* junto com o requisito de estimativa de variação de peso: o dashboard não estima mais a variação de peso. | — |
| **RN-22** | Concordância e discordância são mutuamente exclusivas: a avaliação ocupa um único campo, e trocar de uma para a outra é uma só operação, sem passo intermediário de desmarcação. | coluna `AiHistoryFeedback.rating`, `toggleRating` |
| **RN-23** | Feedback sem avaliação e sem comentário não existe: o registro é removido, de modo que "nunca avaliado" e "avaliado e depois limpo" sejam indistinguíveis. | `upsertAiFeedback` |
| **RN-24** | Qualquer edição de um feedback já lido o devolve à condição de não lido, para que a correção volte a ser sinalizada ao paciente. | `upsertAiFeedback` (`read_at = NULL`) |
| **RN-25** | O desfazimento do vínculo remove o feedback daquele par, pois é conteúdo exibido ao paciente e não registro clínico; as consultas, ao contrário, são preservadas. As mensagens do chat também são preservadas, mas ficam inacessíveis aos dois lados enquanto não houver vínculo (RN-49); se o mesmo par voltar a se vincular, a conversa reaparece. | `unlinkPatient` |
| **RN-26** | Somente interações efetivamente registradas podem receber feedback; consultas de IA sem resposta válida não são persistidas e, portanto, não são avaliáveis. | `saveAIHistory` |
| **RN-27** | O registro em lote é tudo-ou-nada: se qualquer alimento do lote não pertencer ao catálogo acessível ao usuário, nada é gravado e a refeição não é criada. | `saveMealFoodsBatch` |
| **RN-28** | O catálogo de alimentos acessíveis ao usuário é definido pelo **uso** — alimentos presentes em alguma refeição sua — somado aos prescritos por seu nutricionista, e não por `UserFood.created_by`, que é um id polimórfico sem chave estrangeira. | `listAccessibleFoods` |
| **RN-29** | A conta cadastrada pelo nutricionista nasce vinculada a ele, sem convite: quem cria a conta é, por definição, o profissional que vai acompanhá-la, e as credenciais chegam ao paciente pelas mãos dele. A contrapartida é RF-49 — o paciente desfaz o vínculo quando quiser, e a conta permanece sua. | `CreatePatientHandler`, `UnlinkNutritionistHandler` |
| **RN-30** | Conta e vínculo são gravados na mesma transação: uma conta criada sem o vínculo seria indistinguível de um auto-cadastro e ficaria fora da lista do nutricionista, sem ninguém para repará-la. | `CreatePatientHandler` |
| **RN-31** | A busca de alimentos agrupa as porções de mesmo nome (sem distinguir maiúsculas e espaços) em uma única sugestão, escolhendo a prescrita pelo nutricionista, senão a mais usada, senão a usada mais recentemente; nomes que começam com o termo buscado precedem os que apenas o contêm. | `food-search.go` |
| **RN-32** | Uma porção com o mesmo nome e peso de outra já acessível ao usuário é reaproveitada, com os macronutrientes dessa porção, em vez de duplicada ou recusada — tanto no registro manual quanto no lote vindo da foto ou do texto. | `addPortionToMeal`, `findOrCreateNewFood` |
| **RN-33** | Nada do registro por foto, texto ou voz é persistido antes da confirmação na revisão (RF-79). A imagem e o áudio **não são armazenados** em nenhum momento: são repassados ao provedor de IA e descartados ao fim da requisição. | `FoodPhotoHandler`, `FoodTextHandler`, `FoodTranscribeHandler` |
| **RN-34** | Limites de entrada: imagem JPEG, PNG ou WebP de até 5 MB (o cliente reduz o maior lado a 1 024 px antes do envio); áudio WebM, Ogg, MP4, MP3 ou WAV de até 5 MB, com gravação interrompida automaticamente aos 60 s; descrição de até 1 000 caracteres; no máximo 10 alimentos por foto ou descrição. O lote gravado segue RN-06 (até 50 itens, quantidade até 999). | `readFoodPhoto`, `readFoodAudio`, `resizeImage`, `FOOD_AUDIO_MAX_SECONDS`, `foodPhotoMaxItems` |
| **RN-35** | Itens devolvidos pela IA sem nome ou com peso não positivo são descartados e macronutrientes negativos são levados a zero. Se nenhum item restar, a operação responde `422` com mensagem que orienta nova tentativa (outra foto ou outra descrição). | `normalizeFoodPhotoOutput` |
| **RN-36** | A refeição de destino do registro por foto ou texto não tem valor padrão: é escolha obrigatória do usuário na revisão. | `FoodBatchResultDialogComponent.mealType` |
| **RN-37** | As tags de refeição **ordenam, mas não restringem**, a seleção em lote do paciente: para a refeição-alvo vêm primeiro os alimentos que o nutricionista marcou para ela, depois os que o paciente já registrou nela, depois os demais. As tags não são exibidas ao paciente. | `FoodPickerDialogComponent.#rankFor`, `attachUsedMealTypes` |
| **RN-38** | O histórico de refeições visto pelo nutricionista é somente leitura e reaproveita o formato de resposta do diário do paciente; o acesso segue RN-14 (paciente não vinculado responde "não encontrado"). | `ListPatientMealsHandler` |
| **RN-39** | O peso pode ser alterado a qualquer momento, mas o histórico guarda no máximo um registro por dia (virada à meia-noite de Brasília, RN-19): a primeira alteração do dia cria o registro e as seguintes só o atualizam com o último peso. Corrigir o peso no mesmo dia do cadastro atualiza o peso inicial. | `saveDailyWeight`, `dayBounds` |
| **RN-40** | O limite de calorias do dia (RN-44), quando existe, tem prioridade sobre a meta calórica estimada pelo paciente (`User.caloriesBurned`), mas vem dos limites das refeições, guardados à parte: o paciente atualizar peso ou perfil nunca o sobrescreve. Os limites guardam apenas o valor vigente, sem histórico — dias passados são exibidos com o limite atual. | `PatientMealCalorieGoal`, `UserDayComponent`, `UserDashboardComponent` |
| **RN-41** | Todo valor definido pelo nutricionista (limites de calorias das refeições e valores diários de macronutrientes) é opcional e independente: valor nulo ou refeição sem limite significa "não definido", e o que não foi definido não é exibido ao paciente. Valores aceitos: macros de 1 a 1 000 g; refeições de tipo 1 a 4, sem repetição, com limite de 1 a 10 000 kcal. O limite do dia não é aceito na gravação — um `dailyCalories` enviado é ignorado e recalculado (RN-44). Cada gravação substitui o conjunto inteiro de valores, numa transação. | `validateNutritionGoals`, `saveNutritionGoals` |
| **RN-42** | O desfazimento do vínculo remove os limites de calorias e os valores de macronutrientes definidos por aquele nutricionista, na mesma transação, como o feedback (RN-25). | `unlinkPatient`, `deleteNutritionGoals` |
| **RN-43** | Na tela de alimentos do paciente, remover um alimento prescrito remove a prescrição inteira, com todas as marcações de refeição (RN-09); para tirar só uma refeição, o nutricionista edita o alimento. Com o filtro por refeição ativo, aparecem os alimentos com ao menos uma das refeições marcadas; alimentos sem marcação (só os prescritos antes de RN-45) aparecem apenas sem filtro. | `PatientFoodsComponent.confirmDelete`, `PatientFoodsComponent.filteredFoods` |
| **RN-44** | O nutricionista não define o limite de calorias do dia: ele é a soma dos limites das quatro refeições (café da manhã, almoço, lanche, jantar) e só existe quando todas têm limite. Com alguma refeição sem limite, não há limite do dia e o paciente segue com a própria estimativa (`User.caloriesBurned`) no anel, no dashboard e no histórico visto pelo nutricionista. O backend calcula o valor a cada leitura e gravação e o devolve como `dailyCalories`, somente leitura; não é gravado. Na aba Refeições, o cabeçalho mostra "Limite de calorias: 2000 kcal por dia" ou, enquanto faltar refeição, "Defina o limite das 4 refeições para definir o limite diário - 1800 kcal.", com a soma das refeições que já têm limite (sem nenhuma, a parte " - X kcal" é omitida). | `dailyCaloriesFromMeals`, `PatientMealsTabComponent` |
| **RN-45** | Todo alimento prescrito pelo nutricionista tem ao menos uma refeição marcada: criar ou editar sem nenhuma é recusado com `400` ("at least one meal type is required"), e no formulário a última refeição marcada não pode ser desmarcada. Os alimentos registrados pelo paciente não têm essa exigência. | `validatePrescribedMealTypes`, `NutritionistFoodFormComponent.isOnlySelectedMealType` |
| **RN-46** | A anotação da refeição é texto livre de até 2 000 caracteres, no máximo uma por refeição (tipo 1 a 4) e independente do limite de calorias: uma refeição pode ter anotação sem limite e vice-versa. Os espaços das pontas são descartados e texto vazio remove a anotação; cada gravação altera só a refeição enviada. O texto é exibido como texto puro, preservando as quebras de linha, e sai no desfazimento do vínculo, como os limites (RN-42). | `normalizeMealNote`, `saveMealNote`, `deleteMealNotes` |
| **RN-47** | A substituição definida pelo nutricionista liga dois alimentos prescritos ao mesmo paciente e é de mão dupla: ligar a carne ao peixe põe o peixe nas substituições da carne e a carne nas do peixe, e remover a ligação por qualquer um dos lados desfaz os dois. Vale só para aquele paciente, mesmo que o alimento também apareça para outro. Ligar um alimento não prescrito ao paciente é recusado com `404`, e ligar um alimento a ele mesmo, com `400`; religar um par já ligado não muda nada. Tirar a prescrição de um alimento apaga as substituições dele, e o desfazimento do vínculo apaga todas as do par (RN-42). | `sanitizeSubstituteIDs`, `addFoodSubstitutes`, `removeFoodSubstitute`, `deleteFoodSubstitutions`, `deletePatientFoodSubstitutions` |
| **RN-48** | Na troca feita pelo paciente, o alimento sai da refeição e o substituto entra no lugar com as mesmas porções; se o substituto já estava na refeição, as porções se somam, até 999. A troca é uma transação só e só aceita um substituto que o nutricionista ligou àquele alimento para o próprio paciente (senão, `404`). Ela vale para o alimento como foi prescrito: uma porção com peso alterado pelo paciente vira outro alimento (RN-08) e não tem substituições. | `substituteMealFood`, `UserMealStore.replaceFood` |
| **RN-49** | Só os dois lados do vínculo ativo leem ou escrevem no chat. O par vem da sessão e do vínculo, nunca do corpo da requisição; do lado do nutricionista, o paciente da rota é conferido por RN-14. Paciente sem nutricionista vê a conversa vazia e não pode enviar ("não encontrado"), e nutricionista com paciente alheio também recebe "não encontrado". | `patientChatPair`, `nutritionistChatPair`, `verifyPatientOwnership` |
| **RN-50** | A mensagem do chat é texto puro de até 2 000 caracteres (contados em runas, como o contador da tela); os espaços das pontas são descartados e mensagem vazia é recusada com `400`. Quebras de linha são mantidas. A conversa carrega as 500 mensagens mais recentes do par, além do feedback (teto de 200, RNF-22). | `normalizeChatText`, `chatMessageListLimit` |
| **RN-51** | Cada lado só edita ou exclui as próprias mensagens: a operação exige id, par e autor, e qualquer outra combinação responde "não encontrado", sem revelar se a mensagem existe. A exclusão é definitiva. Editar não volta a mensagem a "não lida" — ao contrário do feedback (RN-24) — e a marca "editada" aparece quando a data de edição é posterior à de envio. | `ownMessageScope`, `ChatItem.Edited` |
| **RN-52** | Uma interação do paciente com a IA é "não vista" pelo nutricionista quando foi criada depois da última abertura da aba Histórico de IA daquele paciente, ou sempre, se a aba nunca foi aberta; contam apenas os tipos que a aba exibe (sugestão, substituição e equivalência calórica). O marco da última abertura pertence ao vínculo: some no desvínculo e recomeça vazio num novo vínculo. Os indicadores só contam pacientes com vínculo ativo — mensagens de ex-pacientes, preservadas (RN-25), não contam. | `loadPatientNotifications`, `listedAiHistoryTypes`, `NutritionistPatient.ai_history_seen_at` |

---

## 5. Requisitos Não Funcionais

### 5.1 Segurança

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-01** | As senhas devem ser armazenadas exclusivamente como *hash* bcrypt, com fator de custo padrão da biblioteca, e nunca retornadas em nenhuma resposta da API. | `bcrypt.GenerateFromPassword`; campo `Password` com tag `json:"-"`; DTOs `UserResponse`/`NutritionistResponse` |
| **RNF-02** | O token de sessão deve trafegar em cookie `HttpOnly`, `Secure` e `SameSite=Lax`, inacessível a JavaScript no cliente. | `ctx.SetCookie(...)` nos *handlers* de login |
| **RNF-03** | A validade do cookie deve coincidir com a expiração declarada no token: 30 dias para usuários, 24 horas para nutricionistas. | `LoginHandler`, `NutritionistLoginHandler` |
| **RNF-04** | O sistema deve rejeitar tokens expirados, com assinatura inválida ou cujo algoritmo não seja HMAC. | `parseToken`, `authenticate` |
| **RNF-05** | O sistema deve rejeitar sessões cujo principal não exista mais na base, mesmo com token criptograficamente válido. | `loadPrincipal` |
| **RNF-06** | A autorização deve ser verificada em duas camadas: papel (*middleware*) e propriedade do recurso (*handler*). | `RequireNutritionistAuth` + `verifyPatientOwnership` |
| **RNF-07** | O CORS deve restringir a origem permitida a um valor configurado por variável de ambiente, com credenciais habilitadas e métodos explicitamente enumerados. | `router.Initialize` |
| **RNF-08** | Segredos (chave JWT, chave da API de IA, credenciais de banco) devem ser lidos de variáveis de ambiente, jamais fixados em código. | `os.Getenv`, `api/.env` |
| **RNF-09** | A chave da API de IA deve permanecer restrita ao backend; o cliente nunca se comunica diretamente com o provedor. | `ai.NewClient`, ausência de chamadas externas em `ai.service.ts` |
| **RNF-10** | Corpos de erro do provedor externo devem ser lidos com limite de tamanho, evitando consumo ilimitado de memória em log. | `maxErrorBody` |

### 5.2 Confiabilidade e disponibilidade

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-11** | Falhas do provedor de IA não devem impedir operações essenciais: a finalização de consulta conclui sem resumo e o registro alimentar permanece disponível com preenchimento manual. | `generateConsultationSummary`, `user-meal-form.component.ts` |
| **RNF-12** | Chamadas à IA devem ter tempo limite de 15 segundos e política de repetição que distinga erros transitórios (429 e 5xx) de erros definitivos (4xx). | `ai.Client.timeout`, `APIError.Retryable` |
| **RNF-13** | A criação concorrente da mesma refeição deve ser tolerada, recuperando a linha existente em caso de violação da restrição de unicidade. | `SaveMealFoodHandler` |
| **RNF-14** | Falhas na gravação do histórico de IA não devem impedir a entrega da resposta ao usuário. | `saveAIHistory` |
| **RNF-15** | A verificação de convites pendentes é não crítica e deve falhar silenciosamente. | `InviteNotificationService` |
| **RNF-16** | O banco deve garantir integridade referencial por chaves estrangeiras, com remoção em cascata a partir das entidades-raiz. | `api/db/tables.sql` |
| **RNF-17** | As operações de IA com entrada de mídia têm tempo limite próprio, acima dos 15 s do RNF-12: 45 s para a análise de foto e 30 s para a extração por texto e a transcrição, com até duas tentativas. | `foodPhotoTimeout`, `foodTextTimeout`, `ai.Retry(ctx, 2, ...)` |
| **RNF-18** | O chat aberto e os indicadores do nutricionista (RF-88) devem se manter atualizados sem *polling*: o servidor avisa por *Server-Sent Events* que a conversa mudou e o cliente recarrega a timeline; a conexão envia um sinal de vida a cada 25 s e não pode estar sujeita a tempo limite de escrita no servidor; quando o navegador desiste de reconectar (401/404), o cliente tenta de novo após 2, 5, 10 e 30 s, recarregando a conversa a cada reconexão. | `streamEvents`, `chat.Hub`, `chatStream` |

### 5.3 Desempenho e eficiência

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-19** | Buscas por texto devem exigir no mínimo três caracteres e retornar no máximo cinco resultados. | `SearchUserFoodHandler`, `SearchNutritionistFoodsHandler` |
| **RNF-20** | O autocompletar deve aplicar *debounce* de 300 ms e suprimir requisições para valores repetidos. | `debounceTime`, `distinctUntilChanged` |
| **RNF-21** | Consultas de intervalo do diário devem rejeitar intervalos cuja diferença entre as datas atinja 366 dias ou mais, e devem ser agregadas em uma única instrução SQL. | `mealRangeMaxDays`, `ListMealRangeHandler` |
| **RNF-22** | Listagens de histórico de IA e de consultas devem ser limitadas a 200 registros. | `ListPatientAiHistoryHandler`, `ListPatientConsultationsHandler` |
| **RNF-23** | A listagem de consultas deve utilizar projeção reduzida, omitindo os campos textuais extensos. | `ConsultationListItem` |
| **RNF-24** | O número máximo de *tokens* de saída deve ser limitado por tipo de operação de IA (400 a 800; 2 000 na equivalência calórica, cujo raciocínio consome *tokens* dentro desse teto), contendo custo e latência. | `CallWithMaxTokens` |
| **RNF-25** | O gráfico do dashboard só deve ser instanciado em viewports de largura mínima de 800 px. | `BreakpointObserver` |
| **RNF-26** | As tabelas devem possuir índices para os padrões de acesso predominantes (histórico por usuário e data, convites por e-mail e status, consultas por paciente). | `api/db/tables.sql` |

### 5.4 Usabilidade

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-27** | A interface deve estar integralmente em português brasileiro, com formatação de datas e componentes localizados em `pt-BR`. | `app.config.ts` |
| **RNF-28** | Toda operação assíncrona deve produzir retorno visual — indicador de carregamento, mensagem de sucesso ou mensagem de erro. | `SnackbarService`, `CustomSpinnerComponent` |
| **RNF-29** | Operações falhas de leitura devem oferecer ação de nova tentativa na própria notificação. | `user-day.component.ts`, `user-dashboard.component.ts` |
| **RNF-30** | Operações destrutivas devem exigir confirmação explícita em diálogo, incluindo o abandono de uma tela cujo formulário tenha alterações não salvas. | `ConfirmationDialogComponent`, `unsavedChangesGuard` |
| **RNF-31** | Chamadas de IA de longa duração devem exibir notificação persistente enquanto processam. | `snackbar.open(..., { duration: 0 })` |
| **RNF-32** | O sistema deve oferecer alternância entre tema claro e escuro. | `ThemeService`, `ThemeToggleComponent` |
| **RNF-33** | O layout deve ser responsivo e priorizar o uso em dispositivos móveis para o perfil de paciente. | Tailwind CSS 4, Angular Material |
| **RNF-34** | Campos numéricos de macronutrientes devem impedir a digitação de caracteres decimais e notação científica. | `preventDecimal` |
| **RNF-35** | A captura de mídia deve respeitar o dispositivo e a privacidade: a câmera e a galeria são oferecidas como opções separadas (o Android recente não oferece a câmera num único seletor de imagem); a gravação exibe o tempo decorrido sobre o limite; fechar o diálogo ou encerrar a gravação libera o microfone, apagando o indicador do sistema; o diálogo de ditado não fecha por clique externo, para não perder o texto ou a gravação. | `user-day.component.html`, `FoodTextDialogComponent`, `AudioRecorderService.cancel` |

### 5.5 Manutenibilidade e qualidade de código

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-36** | O frontend deve operar sob modo estrito de TypeScript, incluindo verificação estrita de *templates* e de injeção de dependências. | `tsconfig.json` |
| **RNF-37** | Os componentes devem ser *standalone*, declarando explicitamente suas dependências, sem `NgModules`. | Angular 21 |
| **RNF-38** | O backend deve manter separação de responsabilidades entre roteamento, *middleware*, *handlers*, validadores e esquemas. | estrutura de pastas de `api/` |
| **RNF-39** | O código deve ser submetido a análise estática: ESLint no frontend e formatação `gofmt` no backend. | `ng lint`, convenções Go |
| **RNF-40** | Alterações de esquema devem ser refletidas simultaneamente nos modelos GORM e no DDL de referência. | `api/schemas/`, `api/db/tables.sql` |
| **RNF-41** | O ambiente de desenvolvimento deve ser reproduzível por contêiner para a camada de dados. | `docker-compose.yml` |

### 5.6 Transparência e responsabilidade no uso de IA

Este grupo de requisitos é particularmente relevante para a discussão ética do artigo.

| ID | Requisito | Verificável em |
|---|---|---|
| **RNF-42** | Toda recomendação gerada por IA deve ser rastreável: requisição, contexto utilizado e resposta devem ser persistidos de forma auditável, junto com o modelo que respondeu, a versão dos *prompts*, os *tokens* de entrada, saída e raciocínio, a latência e o número de tentativas. | `UserAiHistory`, `ai.Client.Metrics`, `aiMetricsColumns` |
| **RNF-43** | O profissional de nutrição vinculado deve ter acesso íntegro ao histórico de recomendações fornecidas ao seu paciente. | `ListPatientAiHistoryHandler` |
| **RNF-44** | Os *prompts* devem conter salvaguardas explícitas contra diagnóstico médico, prescrição clínica e substituição do profissional. | `ai/prompt.go` |
| **RNF-45** | O modelo deve ser instruído a fundamentar valores nutricionais em fontes de referência reconhecidas (TACO, USDA ou equivalentes) e a não fabricar dados. | `ai/prompt.go` |
| **RNF-46** | As respostas devem ser obtidas com temperatura baixa (0,2), raciocínio desligado e formato de resposta forçado a objeto JSON, reduzindo variabilidade e garantindo interpretabilidade programática. A equivalência calórica é a exceção: usa raciocínio `low` para acertar a conta, e o modelo então só aceita a temperatura padrão. | `ChatRequest` |
| **RNF-47** | Os valores estimados pela IA devem permanecer editáveis pelo usuário antes da persistência, mantendo-o como decisor final. | `user-meal-form.component.ts`, `FoodBatchResultDialogComponent` |
| **RNF-48** | O resumo de consulta gerado por IA deve ser explicitamente destinado ao nutricionista, e não ao paciente, e sintetizar apenas informações fornecidas no contexto. | *prompt* `consultationSummarySystem` |
| **RNF-49** | O juízo profissional sobre uma recomendação automatizada deve chegar ao paciente pelo mesmo canal em que a recomendação foi dada, fechando o ciclo de supervisão humana sobre a IA. | `listChatTimeline`, `NutritionistChatComponent` |
| **RNF-50** | A escrita e a leitura de feedback devem ser autorizadas no servidor em duas etapas — o paciente pertence ao nutricionista e a interação pertence ao paciente — sem depender de ocultação de controles na interface. | `authorizeFeedbackWrite` |
| **RNF-51** | O estado de leitura do feedback não deve ser exposto ao nutricionista: ele serve apenas para sinalizar novidade ao paciente. O mesmo vale para as mensagens do chat, nos dois sentidos: não há recibo de leitura, a leitura só alimenta o indicador de quem recebe e não gera aviso ao outro lado. | `AiHistoryFeedbackResponse` (sem `read_at`), `ChatItem.Unread`, `respondChatRead` |
| **RNF-52** | No registro por foto, texto e voz, o provedor de IA recebe apenas a mídia ou a descrição; o perfil nutricional do usuário (RF-28) não é enviado, minimizando os dados pessoais transferidos a terceiros. | `BuildMessagesFoodPhoto`, `BuildMessagesFoodText` |

---

## 6. Restrições de projeto

| ID | Restrição |
|---|---|
| **RE-01** | Frontend em Angular 21 com componentes *standalone*, Angular Material (tema *azure-blue*) e Tailwind CSS 4. |
| **RE-02** | Backend em Go 1.23 com Gin, GORM e `golang-jwt/v5`. |
| **RE-03** | Banco de dados MySQL 8; nomes de tabela em `PascalCase` e colunas em `snake_case`. |
| **RE-04** | Provedor de IA: OpenAI. API de *chat completions* com o modelo `gpt-6-luna` em todas as operações de texto e imagem; API de transcrição com `gpt-4o-mini-transcribe` para o ditado. |
| **RE-05** | Todos os endpoints agrupados sob o prefixo `/api`; base configurável por ambiente (`http://localhost:8080/api` em desenvolvimento, `/api` em produção). |
| **RE-06** | Autenticação exclusivamente por cookie; não há suporte a cabeçalho `Authorization` nem a *refresh token*. |
| **RE-07** | Valores nutricionais representados como inteiros, sem casas decimais, em toda a pilha. |
| **RE-08** | Enumerações persistidas como inteiros (`tinyint`), sem tabelas de domínio. |
| **RE-09** | Entrega como aplicação web responsiva; não há aplicativo nativo. A arquitetura alvo propõe um aplicativo Android/iOS em Angular + Capacitor sobre o mesmo código ([`arquitetura-alvo.md`](arquitetura-alvo.md), seção 14.1), o que exigirá revisar RE-06 e RE-09. |
| **RE-10** | Ausência de camada de *cache* e de fila de processamento assíncrono; as chamadas de IA são síncronas ao ciclo de requisição HTTP. |

---

## 7. Rastreabilidade

### 7.1 Requisitos funcionais × endpoints da API

| Endpoint | Método | Autorização | Requisitos |
|---|---|---|---|
| `/api/user` | POST | Público | RF-01, RF-02, RF-39 |
| `/api/user` | PUT | Usuário | RF-08, RF-39 |
| `/api/user/weight-history` | GET | Usuário | RF-40 |
| `/api/user/weight` | PUT | Usuário | RF-39, RF-40 |
| `/api/user/goals` | GET | Usuário | RF-41, RF-43 |
| `/api/user/meal-notes` | GET | Usuário | RF-42 |
| `/api/user/food-substitutes` | GET | Usuário | RF-22 |
| `/api/user` | DELETE | Usuário | RF-09 |
| `/api/nutritionist` | POST | Público | RF-03 |
| `/api/auth/signIn` | POST | Público | RF-04 |
| `/api/auth/nutritionist/signIn` | POST | Público | RF-04 |
| `/api/auth/logout` | POST | Público | RF-05 |
| `/api/sessionInfo` | GET | Opcional | RF-06, RF-07 |
| `/api/meal/food` | POST | Usuário | RF-11, RF-12, RF-15 |
| `/api/meal/food` | DELETE | Usuário | RF-16 |
| `/api/meal` | GET | Usuário | RF-13, RF-17, RF-18 |
| `/api/meal/range` | GET | Usuário | RF-33, RF-34 |
| `/api/food` | GET | Usuário | RF-19 |
| `/api/food/search` | GET | Usuário | RF-14, RF-47 |
| `/api/meal/food/batch` | POST | Usuário | RF-20 |
| `/api/meal/food/batch/new` | POST | Usuário | RF-79, RF-80 |
| `/api/meal/food/substitute` | POST | Usuário | RF-22 |
| `/api/ai/food/macro` | POST | Usuário | RF-23 |
| `/api/ai/food/replace` | POST | Usuário | RF-24, RF-25, RF-28, RF-30 |
| `/api/ai/food/suggestion` | POST | Usuário | RF-26, RF-28, RF-30 |
| `/api/ai/food/swap` | POST | Usuário | RF-27, RF-30 |
| `/api/ai/food/photo` | POST | Usuário | RF-76 |
| `/api/ai/food/text` | POST | Usuário | RF-77 |
| `/api/ai/food/transcribe` | POST | Usuário | RF-78 |
| `/api/user/invites` | GET | Usuário | RF-45 |
| `/api/user/invites/:id` | PUT | Usuário | RF-46 |
| `/api/user/nutritionist` | GET / DELETE | Usuário | RF-49 |
| `/api/nutritionist/invite` | POST | Nutricionista | RF-44 |
| `/api/nutritionist/patients` | GET / POST | Nutricionista | RF-50, RF-48 |
| `/api/nutritionist/patients/:id` | GET / DELETE | Nutricionista | RF-51, RF-49 |
| `/api/nutritionist/patients/:id/foods` | GET / POST | Nutricionista | RF-52, RF-53 |
| `/api/nutritionist/patients/:id/foods/:foodId` | PUT / DELETE | Nutricionista | RF-52, RF-53 |
| `/api/nutritionist/patients/:id/foods/:foodId/substitutes` | POST | Nutricionista | RF-61 |
| `/api/nutritionist/patients/:id/foods/:foodId/substitutes/:substituteId` | DELETE | Nutricionista | RF-61 |
| `/api/nutritionist/patients/:id/meals` | GET | Nutricionista | RF-54 |
| `/api/nutritionist/patients/:id/goals` | GET / PUT | Nutricionista | RF-57, RF-58, RF-59, RF-43 |
| `/api/nutritionist/patients/:id/meal-notes` | GET | Nutricionista | RF-60 |
| `/api/nutritionist/patients/:id/meal-notes/:mealType` | PUT | Nutricionista | RF-60 |
| `/api/nutritionist/foods/search` | GET | Nutricionista | RF-55 |
| `/api/nutritionist/patients/:id/ai-history` | GET | Nutricionista | RF-56 |
| `/api/nutritionist/patients/:id/ai-history/seen` | POST | Nutricionista | RF-87 |
| `/api/nutritionist/notifications` | GET | Nutricionista | RF-86 |
| `/api/nutritionist/patients/:id/notifications` | GET | Nutricionista | RF-83, RF-87 |
| `/api/nutritionist/stream` | GET | Nutricionista | RF-88 |
| `/api/nutritionist/patients/:id/consultations` | GET / POST | Nutricionista | RF-62, RF-68 |
| `/api/nutritionist/patients/:id/consultations/:consultationId` | GET / PUT | Nutricionista | RF-63 |
| `/api/nutritionist/patients/:id/consultations/:consultationId/finalize` | POST | Nutricionista | RF-64, RF-65, RF-66, RF-67 |
| `/api/nutritionist/patients/:id/consultation-summary` | GET | Nutricionista | RF-69 |
| `/api/nutritionist/patients/:id/ai-history/:historyId/feedback` | PUT / DELETE | Nutricionista | RF-70, RF-71, RF-72 |
| `/api/user/chat` | GET | Paciente | RF-74, RF-81, RF-84 |
| `/api/user/chat/unread` | GET | Paciente | RF-73 |
| `/api/user/chat/read` | POST | Paciente | RF-75 |
| `/api/user/chat/stream` | GET | Paciente | RF-85 |
| `/api/user/chat/messages` | POST | Paciente | RF-81 |
| `/api/user/chat/messages/:messageId` | PUT / DELETE | Paciente | RF-82 |
| `/api/nutritionist/patients/:id/chat` | GET | Nutricionista | RF-81, RF-83, RF-84 |
| `/api/nutritionist/patients/:id/chat/unread` | GET | Nutricionista | RF-83 |
| `/api/nutritionist/patients/:id/chat/read` | POST | Nutricionista | RF-83 |
| `/api/nutritionist/patients/:id/chat/stream` | GET | Nutricionista | RF-85 |
| `/api/nutritionist/patients/:id/chat/messages` | POST | Nutricionista | RF-81 |
| `/api/nutritionist/patients/:id/chat/messages/:messageId` | PUT / DELETE | Nutricionista | RF-82 |

### 7.2 Requisitos × entidades persistidas

| Entidade | Requisitos que a utilizam |
|---|---|
| `User` | RF-01, RF-02, RF-08, RF-09, RF-28, RF-51, RF-48 |
| `Nutritionist` | RF-03, RF-04, RF-50 |
| `UserFood` | RF-11, RF-14, RF-15, RF-16, RF-52, RF-55, RF-19, RF-20, RF-80 |
| `UserDayMeal` | RF-11, RF-12, RF-13, RF-17, RF-33, RF-19, RF-20, RF-80 |
| `MealFood` | RF-11, RF-16, RF-18, RF-34, RF-19, RF-20, RF-80, RF-22 |
| `UserAiHistory` | RF-30, RF-56, RF-70, RF-74, RF-86, RF-87 |
| `PatientInvite` | RF-44, RF-45, RF-46 |
| `NutritionistPatient` | RF-46, RF-47, RF-50, RF-51, RF-48, RF-49, RF-86, RF-87 |
| `NutritionistPatientFood` | RF-47, RF-52, RF-55, RF-61 |
| `Consultation` | RF-62 a RF-69 |
| `AiHistoryFeedback` | RF-70 a RF-75, RF-84 |
| `FoodMealType` | RF-20, RF-53, RF-59 |
| `UserWeightHistory` | RF-39, RF-40 |
| `PatientNutritionGoal` | RF-58, RF-41 |
| `PatientMealCalorieGoal` | RF-57, RF-59, RF-41, RF-43 |
| `PatientMealNote` | RF-60, RF-42 |
| `PatientFoodSubstitution` | RF-61, RF-22 |
| `ChatMessage` | RF-73, RF-75, RF-81 a RF-83, RF-85, RF-86 |

### 7.3 Requisitos de IA × artefatos de *prompt*

| *Prompt* (`api/ai/prompt.go`) | Operação | Requisitos |
|---|---|---|
| `foodMacroSystem` + `userfoodMacro` | Estimativa de macronutrientes | RF-23, RNF-45 |
| `system` + `userFoodReplaceV2` | Substituição de alimento | RF-24, RF-25, RN-17, RN-18 |
| `system` + `userFoodSuggestion` | Escolha entre candidatos | RF-26, RN-17, RN-18 |
| `system` + `userFoodCalorieEquiv` | Equivalência calórica | RF-27, RNF-45 |
| `consultationSummarySystem` + `userConsultationSummary` | Resumo de consulta | RF-65, RF-66, RNF-48 |
| `foodPhotoSystem` + `userFoodPhoto` | Identificação dos alimentos da foto | RF-76, RNF-45, RNF-52 |
| `foodTextSystem` + `userFoodText` | Extração dos alimentos da descrição | RF-77, RNF-45, RNF-52 |
| `FoodTranscriptionPrompt` | Dica de vocabulário para a transcrição (exemplo de fala com alimentos e medidas caseiras) | RF-78 |

> `userFoodReplace` (versão 1) permanece no arquivo mas **não é referenciado** por nenhuma
> função construtora de mensagens; a operação de substituição utiliza `userFoodReplaceV2`.

---

## 8. Observações de consistência identificadas

Registradas para transparência metodológica do trabalho — são divergências entre camadas
observadas no código atual, e não requisitos.

| # | Observação | Localização |
|---|---|---|
| 1 | Os validadores de criação e atualização de usuário aceitam `dietType` no intervalo de 1 a 4, enquanto a enumeração `UserDietType` define apenas três valores (1 = Tradicional, 2 = Vegetariana, 3 = Vegana). O valor 4 é aceito pela API sem correspondência semântica. | `user-save-validator.go`, `user-update-validator.go`, `user-diet-type.go` |
| 2 | O cadastro de usuário verifica unicidade de e-mail apenas na tabela `User`, ao passo que o cadastro de nutricionista verifica em ambas. É possível, portanto, criar um usuário com e-mail já pertencente a um nutricionista. | `CreateUserHandler` vs. `CreateNutritionistHandler` |
| 3 | A rota `/user-meal/new` está declarada sem *guard* de autenticação, diferentemente das demais rotas de usuário. | `app.routes.ts` |
| 4 | O cliente envia `{ foodName, weight }` para a estimativa de macronutrientes, enquanto o *prompt* documenta o formato `{ food: { name, weight } }`. O *handler* serializa a carga recebida integralmente como contexto, de modo que a operação funciona, mas a divergência de contrato permanece. | `ai.service.ts`, `GetFoodMacroHandler`, `userfoodMacro` |
| 5 | O validador `SaveUserFoodRequest` está definido mas não é invocado por nenhum *handler*; a validação de alimentos ocorre diretamente em `SaveMealFoodHandler`. | `user-food-save-validator.go` |
| 6 | A restrição de edição do diário a "hoje e ontem" (RN-10) é aplicada apenas na interface; a API aceita registros em qualquer data válida. | `UserDayComponent` vs. `SaveMealFoodHandler` |
| 7 | O registro por foto, texto e voz **não grava** `UserAiHistory`. Essas interações ficam fora do histórico auditável (RNF-42) e da revisão pelo nutricionista (RNF-43, RF-70) — o que ele vê são apenas os alimentos que o paciente confirmou no diário. A escolha é coerente com a minimização de dados (RN-33), mas deve ser declarada como limitação do ciclo de supervisão. | `FoodPhotoHandler`, `FoodTextHandler` vs. `saveAIHistory` |

---

*Documento gerado a partir da análise do código-fonte do repositório. Última revisão: outubro de 2026.*

---

## Apêndice A. Correspondência com a numeração anterior a 12/2026

Só os identificadores que mudaram; os demais continuam iguais. O antigo RF-33 (estimativa de
variação de peso), já removido, saiu da lista.

**Requisitos funcionais:** RF-19 → RF-23, RF-20 → RF-24, RF-21 → RF-25, RF-22 → RF-26, RF-23 → RF-27, RF-24 → RF-28, RF-25 → RF-29, RF-26 → RF-30, RF-27 → RF-31, RF-28 → RF-32, RF-29 → RF-33, RF-30 → RF-34, RF-31 → RF-35, RF-32 → RF-36, RF-34 → RF-37, RF-35 → RF-44, RF-36 → RF-45, RF-37 → RF-46, RF-38 → RF-47, RF-39 → RF-50, RF-40 → RF-51, RF-41 → RF-52, RF-42 → RF-55, RF-43 → RF-56, RF-44 → RF-62, RF-45 → RF-63, RF-46 → RF-64, RF-47 → RF-65, RF-48 → RF-66, RF-49 → RF-67, RF-50 → RF-68, RF-51 → RF-69, RF-52 → RF-70, RF-53 → RF-71, RF-54 → RF-72, RF-55 → RF-73, RF-56 → RF-74, RF-57 → RF-75, RF-58 → RF-19, RF-59 → RF-20, RF-60 → RF-48, RF-61 → RF-49, RF-62 → RF-89, RF-63 → RF-90, RF-64 → RF-91, RF-65 → RF-92, RF-66 → RF-93, RF-67 → RF-94, RF-68 → RF-95, RF-69 → RF-96, RF-70 → RF-97, RF-71 → RF-98, RF-72 → RF-99, RF-73 → RF-100, RF-74 → RF-101, RF-75 → RF-102, RF-76 → RF-103, RF-77 → RF-21, RF-78 → RF-76, RF-79 → RF-77, RF-80 → RF-78, RF-81 → RF-79, RF-82 → RF-80, RF-83 → RF-104, RF-84 → RF-53, RF-85 → RF-54, RF-86 → RF-38, RF-87 → RF-39, RF-88 → RF-40, RF-89 → RF-57, RF-90 → RF-58, RF-91 → RF-59, RF-92 → RF-41, RF-93 → RF-43, RF-94 → RF-60, RF-95 → RF-42, RF-96 → RF-61, RF-97 → RF-22, RF-98 → RF-81, RF-99 → RF-82, RF-100 → RF-83, RF-101 → RF-84, RF-102 → RF-85, RF-103 → RF-86, RF-104 → RF-87, RF-105 → RF-88.

**Requisitos não funcionais:** RNF-17 → RNF-19, RNF-18 → RNF-20, RNF-19 → RNF-21, RNF-20 → RNF-22, RNF-21 → RNF-23, RNF-22 → RNF-24, RNF-23 → RNF-25, RNF-24 → RNF-26, RNF-25 → RNF-27, RNF-26 → RNF-28, RNF-27 → RNF-29, RNF-28 → RNF-30, RNF-29 → RNF-31, RNF-30 → RNF-32, RNF-31 → RNF-33, RNF-32 → RNF-34, RNF-33 → RNF-36, RNF-34 → RNF-37, RNF-35 → RNF-38, RNF-36 → RNF-39, RNF-37 → RNF-40, RNF-38 → RNF-41, RNF-39 → RNF-42, RNF-40 → RNF-43, RNF-41 → RNF-44, RNF-42 → RNF-45, RNF-43 → RNF-46, RNF-44 → RNF-47, RNF-45 → RNF-48, RNF-46 → RNF-49, RNF-47 → RNF-50, RNF-48 → RNF-51, RNF-49 → RNF-53, RNF-50 → RNF-54, RNF-51 → RNF-55, RNF-52 → RNF-56, RNF-53 → RNF-57, RNF-54 → RNF-58, RNF-55 → RNF-59, RNF-56 → RNF-60, RNF-57 → RNF-61, RNF-58 → RNF-62, RNF-59 → RNF-63, RNF-60 → RNF-64, RNF-61 → RNF-65, RNF-62 → RNF-66, RNF-63 → RNF-67, RNF-64 → RNF-68, RNF-65 → RNF-69, RNF-66 → RNF-70, RNF-67 → RNF-71, RNF-68 → RNF-72, RNF-69 → RNF-73, RNF-70 → RNF-74, RNF-71 → RNF-75, RNF-72 → RNF-76, RNF-73 → RNF-17, RNF-74 → RNF-35, RNF-75 → RNF-52, RNF-76 → RNF-77, RNF-77 → RNF-18.
