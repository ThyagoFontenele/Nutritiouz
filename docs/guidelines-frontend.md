# Guidelines — Frontend (Angular 21)

Este documento define as convenções, arquitetura e boas práticas a serem seguidas no desenvolvimento do frontend do Nutritiouz.

---

## 1. Stack

| Item | Versão / Valor |
|---|---|
| Angular | 21 (standalone components, sem NgModules) |
| Linguagem | TypeScript 5.9 (strict mode total) |
| UI | Angular Material 21 + Angular CDK |
| Tema | Material azure-blue (prebuilt) |
| Estilização | SCSS + Tailwind CSS 4 |
| Reatividade | Signals + RxJS 7.8 |
| Locale | `pt-BR` (Brazilian Portuguese) |
| Testes | Karma + Jasmine |
| Lint | ESLint (angular-eslint + typescript-eslint + stylistic) |

---

## 2. Estrutura de Pastas

```
frontend/src/app/
├── app-context.ts             # Estado global de sessão (BehaviorSubject)
├── app.config.ts              # Providers globais
├── app.routes.ts              # Definição de rotas
├── default-interceptor.ts     # HTTP interceptor (withCredentials)
├── session-info.service.ts    # Carrega sessão no startup
├── guards/                    # auth.guard, login.guard, nutritionist.guard, unsaved-changes.guard
├── login/ | register/         # Auth de usuário comum
├── nutritionist-register/     # Auth de nutricionista
├── user/                      # Rotas e serviços do usuário final
│   ├── user-day/              # Tela principal (meals do dia)
│   ├── user-profile/
│   ├── shared/meal-note-view-dialog/  # Anotação da refeição, só leitura
│   ├── shared/food-substitute-dialog/ # Troca de um alimento da refeição pela substituição do nutricionista
│   ├── user-goals.service.ts  # GET /user/goals, /user/meal-notes e /user/food-substitutes — o que o nutricionista definiu
│   └── user.service.ts
├── nutritionist/              # Rotas e serviços do nutricionista
│   ├── patient-list/
│   ├── patient-detail/        # Ficha do paciente (abas Perfil, Refeições, Histórico de IA)
│   │   ├── patient-meals-tab/             # Aba Refeições: 4 cartões de refeição, card Alimentos + macros diários
│   │   ├── calorie-goal-dialog/           # Limite de calorias do dia ou de uma refeição
│   │   ├── meal-note-dialog/              # Anotação de como montar uma refeição
│   │   └── nutritionist-food-form/        # Prescrever/editar alimento
│   ├── patient-foods/         # Alimentos do paciente: lista com tags, filtro por refeição e substituições
│   │   └── food-substitutes-dialog/       # Escolha das substituições de um alimento
│   └── nutritionist.service.ts
└── shared/                    # Componentes e serviços compartilhados
    ├── user-meal.store.ts     # Store de signals para refeições
    ├── ai.service.ts          # Chamadas para endpoints /ai/*
    ├── audio-recorder.service.ts  # Gravação do ditado (MediaRecorder)
    ├── image-resize.ts        # Reduz a foto antes do upload
    ├── portion-scaler.ts      # Recalcula macros ao mudar o peso
    ├── nutrition-goals.ts     # NutritionGoals (limites do nutricionista) + helpers por refeição
    ├── meal-note.ts           # MealNote (anotação de como montar a refeição) + helpers
    ├── food-substitution.ts   # FoodSubstitutes + helpers que ligam/desligam os dois lados na lista local
    ├── food-card/             # Card do alimento; slot de conteúdo e botão de substituir (substitutable)
    ├── food-select-list/      # Busca + lista de marcar, com - e + opcionais (seleção em lote e substituições)
    ├── meal-card/             # Cartão de refeição (diário do paciente; aba Refeições com expandable=false)
    ├── nutrient-item/         # Macro do dia; mostra "Xg / Yg" quando há valor do nutricionista
    ├── nutritiouz-toolbar/
    ├── confirmation-dialog/
    ├── food-ai-result-dialog/
    ├── food-replace-dialog/
    ├── food-candidates-dialog/
    └── food-calorie-swap-dialog/
```

**Regra:** componentes específicos de um domínio ficam dentro de `user/` ou `nutritionist/`. Apenas o que é genuinamente reutilizável entre os dois perfis vai para `shared/`.

---

## 3. Componentes

- **Sempre standalone**. Importe explicitamente todas as dependências (`imports: [...]`).
- Um componente por pasta, com 4 arquivos: `.ts`, `.html`, `.scss`, `.spec.ts`.
- Nomeie a pasta e os arquivos no formato `kebab-case` (`user-day`, `food-replace-dialog`).
- Selector com prefixo `app-` (padrão Angular CLI).
- Mantenha o `.ts` enxuto — lógica de negócio vai para serviços ou stores.

```ts
@Component({
  selector: 'app-user-day',
  standalone: true,
  imports: [CommonModule, MatCardModule, ...],
  templateUrl: './user-day.component.html',
  styleUrl: './user-day.component.scss'
})
export class UserDayComponent { /* ... */ }
```

---

## 4. Estado e Reatividade

Há **duas formas oficiais** de manter estado global, conforme o domínio:

### 4.1 `AppContext` (sessão)
Localizado em `app/app-context.ts`. Singleton com `BehaviorSubject` que guarda:
- `user` ou `nutritionist` (conforme o papel)
- `role: 'user' | 'nutritionist'`
- `today: Date`

Para esperar a sessão estar pronta em qualquer ponto da aplicação:
```ts
AppContext.ready$.subscribe(sessionInfo => { ... });
```

### 4.2 `UserMealStore` (refeições do dia)
Localizado em `app/shared/user-meal.store.ts`. Store **signal-based** com:
- `meals`, `loading`, `error` (signals)
- `totalCalories`, `totalProteins`, `totalFats`, `totalCarbs` (computed)
- Métodos: `setMeals`, `addFood`, `removeFood`, `updateFood`, `removeMeal`, `reset`

**Regra:** não duplique estado de refeições em componentes — sempre leia/escreva via store.

### 4.3 Limites de calorias e macros do nutricionista (`NutritionGoals`)
Modelo em `app/shared/nutrition-goals.ts`: `dailyCalories` (limite de calorias do dia — somente leitura, calculado pelo backend como a soma dos limites das quatro refeições; `null` se alguma não tem limite), `protein`, `carbs`, `fats` (valores diários de macronutrientes; `null` = não definido) e `meals` (limite de calorias por refeição; refeição ausente = sem limite). Na UI o termo é sempre "limite de calorias", nunca "meta" — "meta" fica para o objetivo e a estimativa do próprio paciente. Não há store:
- **Nutricionista:** `PatientDetailComponent` carrega paciente e limites juntos (`forkJoin`) e guarda os limites num signal `goals` passado à aba Refeições (`patient-meals-tab`), o único lugar onde eles são editados: os macros e o limite de cada refeição. O limite do dia não é editável: o cabeçalho mostra "Limite de calorias: X kcal por dia" quando `dailyCalories` não é nulo, senão o aviso "Defina o limite das 4 refeições para definir o limite diário - X kcal." (com a soma das refeições já definidas; sem nenhuma, sem o " - X kcal"). Cada salvamento envia o objeto **inteiro** (`PUT` substitui tudo) e usa o `dailyCalories` da resposta — use `withMealCalorieGoal` para trocar só uma refeição; o `dailyCalories` enviado é ignorado pelo backend. A aba é só configuração: os cards (`app-meal-card` com `[expandable]="false"`, painel desabilitado sem seta) mostram o limite e os botões de limite e anotação, sem corpo. Os alimentos prescritos ficam em `nutritionist/patient-foods/` (`/nutritionist/patients/:id/foods`), aberta pelo card **Alimentos**, entre as refeições e os macros (que vêm por último, opcionais): a lista inteira com as tags (`showMealTypes`) e o filtro por chips; com um chip só marcado, **Adicionar** já abre o form com aquela refeição. A ficha guarda a aba aberta em `?tab=` (`profile`, `meals`, `ai-history`), e o voltar da tela de alimentos passa `[backQueryParams]="{ tab: 'meals' }"` ao `nutritiouz-toolbar`.
- **Paciente:** `UserGoalsService.getMyGoals()`. O limite de calorias do dia, quando existe (as quatro refeições com limite), substitui `caloriesBurned` como teto do anel de calorias (`user-day`, `user-dashboard` — indicador "Limite X kcal" e linha "Limite" — e o `patient-meal-history` do nutricionista). Valor não definido **não aparece**: nada de "0g" ou placeholder.

### 4.4 Anotações das refeições (`MealNote`)
Modelo em `app/shared/meal-note.ts`: `{ mealType, notes }`, texto livre de até `MEAL_NOTE_MAX_LENGTH` (2000) caracteres sobre como o paciente deve montar a refeição; refeição ausente = sem anotação. Independe dos limites e tem endpoints próprios, então também não há store:
- **Nutricionista:** a aba Refeições carrega a lista (`listPatientMealNotes`) ao abrir. O botão `sticky_note_2` no header de cada card abre a `meal-note-dialog`, que fecha com `{ notes }` (vazio = remover) e salva **só aquela refeição** (`savePatientMealNote`, `PUT` por refeição) — use `withMealNote` para atualizar a lista local. Com anotação o ícone fica preenchido e na cor primária.
- **Paciente:** `UserGoalsService.getMyMealNotes()` no `user-day`. Só a refeição com anotação ganha o ícone `sticky_note_2` no header do card, em qualquer dia (fica fora do `@if` da janela de edição), e uma refeição sem registro mas com anotação ganha um card vazio, como acontece com o limite. O clique abre a `meal-note-view-dialog`, só leitura. O texto é sempre interpolado (`{{ }}` com `white-space: pre-line`), nunca `innerHTML`.

### 4.5 Substituições de alimentos (`FoodSubstitutes`)
O nutricionista liga alimentos prescritos ao paciente como substituíveis entre si (carne ↔ peixe). A ligação é de mão dupla e vale só para aquele paciente; o backend a grava nos dois sentidos. Modelo e helpers em `app/shared/food-substitution.ts`. Não há store:
- **Nutricionista:** `GET .../foods` traz `substituteIds` em cada alimento (ausente quando vazio), e `PatientFoodsComponent` mapeia os ids para os alimentos da própria lista (`substitutesByFood`). Cada `app-food-card` recebe, pelo slot de conteúdo, a seção **Substituições**: chips removíveis e o botão **Adicionar substituição**, que abre a `food-substitutes-dialog` só com os alimentos ainda não ligados. A dialog usa a `app-food-select-list` — a mesma lista da seleção em lote do paciente, sem `quantities`, logo sem os botões de - e + — e grava ao confirmar. Na tela, atualize os dois lados com `linkSubstitutes`/`unlinkSubstitutes`, e use `withoutFood` ao remover um alimento (o backend apaga as ligações dele). A resposta da edição de um alimento não traz `substituteIds`: preserve os da lista.
- **Paciente:** `UserGoalsService.getMyFoodSubstitutes()` no `user-day`. O alimento da refeição com substituições recebe `[substitutable]="true"` no `app-food-card`, que mostra o botão `swap_horiz` só com `editable` (janela de edição) e emite `substituteFood`. O card não abre a dialog porque a `food-substitute-dialog` também desenha `app-food-card` (seria import circular): quem abre é o `user-day`. A dialog mostra os substitutos com as porções do alimento que sai, grava pelo `POST /meal/food/substitute` e atualiza a store com `replaceFood`, que troca no mesmo lugar. A ligação é por id do alimento: uma porção com peso alterado pelo paciente é outro alimento e não tem substituições.

### 4.6 Quando criar um novo store
Crie um store somente quando:
1. O estado for compartilhado por **dois ou mais componentes não relacionados por rota**.
2. Houver derivações computadas que façam sentido reutilizar.

Caso contrário, use signals locais no próprio componente.

---

## 5. HTTP e Comunicação com a API

- **`DefaultInterceptor`** (`app/default-interceptor.ts`) adiciona `withCredentials: true` em todas as requisições. Nunca defina manualmente o header `Authorization` — o cookie JWT é enviado automaticamente pelo navegador.
- Base URL via `environment.ts`:
  - Dev: `http://localhost:8080/api`
  - Prod: `/api` (mesmo domínio)
- Cada feature deve ter seu próprio service (`user.service.ts`, `nutritionist.service.ts`, `login.service.ts`, etc.).
- Retorne `Observable<T>` dos services; só faça `.subscribe()` no componente.
- Trate erros com `catchError` no service ou no componente, exibindo feedback via `MatSnackBar`.

---

## 6. Roteamento e Guards

Rotas declaradas em `app/app.routes.ts`. Quatro guards disponíveis:

| Guard | Tipo | Responsabilidade |
|---|---|---|
| `authGuard` | `canActivate` | Exige sessão de usuário. Nutricionistas são redirecionados para `/nutritionist/patients`. |
| `loginGuard` | `canActivate` | Bloqueia acesso a páginas de auth quando o usuário já está logado. |
| `nutritionistGuard` | `canActivate` | Exige sessão com role `nutritionist`. |
| `unsavedChangesGuard` | `canDeactivate` | Pede confirmação antes de sair de uma tela com formulário não salvo. |

**Regra:** toda rota nova precisa decidir qual guard usar. Rotas públicas (raríssimas) devem ser explicitamente documentadas.

### 6.1 Telas com formulário longo

Telas preenchidas ao longo de um atendimento (ex.: `consultation-detail`) devem proteger o rascunho em duas frentes:

1. `canDeactivate: [unsavedChangesGuard]` na rota — cobre voltar, links e o botão de voltar do navegador. O componente só precisa implementar `UnsavedChangesAware` (`hasUnsavedChanges(): boolean`); a confirmação é do guard, para o aviso ser o mesmo em toda a aplicação.
2. `host: { '(window:beforeunload)': 'onBeforeUnload($event)' }` no componente — recarregar ou fechar a aba não passa pelo router.

Depois de salvar com sucesso, chame `form.markAsPristine()`: sem isso o próprio guard barra a navegação pós-salvamento.

---

## 7. Convenções TypeScript

Modo strict completo está ativo (`strict`, `strictTemplates`, `strictInjectionParameters`, `strictInputAccessModifiers`). Em particular:

- **Sem `any`**. Use tipos explícitos ou `unknown` quando o tipo for genuinamente desconhecido.
- **Modelos** ficam em arquivos `*.model.ts` ou `*.ts` específicos (ex.: `user.ts`, `nutritionist.ts`, `session-info.model.ts`).
- Use `readonly` em propriedades que não devem mudar após a construção.
- Prefira **inject()** sobre injeção via construtor em novos componentes/serviços (padrão Angular 17+).

---

## 8. Estilização

- Estilos componentizados em SCSS — escopo do Angular impede vazamento.
- **Tailwind** é a primeira escolha para layout, espaçamento e utilitários. Use SCSS apenas quando Tailwind não cobrir (animações complexas, seletores específicos, temas).
- Variáveis globais SCSS em `src/_variables.scss`.
- Estilos do Material em `src/mat-styles.scss`.
- **Nunca** use `!important` exceto para sobrescrever estilos do Material após esgotar outras opções.

---

## 9. UX e Feedback

- Snackbar global está configurado com `duration: 2500ms`. Use sempre o `MatSnackBar` para mensagens transitórias.
- Diálogos de confirmação devem usar o `ConfirmationDialogComponent` compartilhado.
- Spinner de loading global: `CustomSpinnerComponent`.
- Mensagens devem estar em **português brasileiro** (`pt-BR`).
- Datas devem ser formatadas com o `MAT_DATE_LOCALE` configurado.

---

## 10. IA / Endpoints `/ai/*`

Toda integração com IA passa por `app/shared/ai.service.ts`, que conversa com o backend (não com OpenAI direto). Diálogos relacionados:
- `food-ai-result-dialog` — exibe o resultado da substituição, da sugestão e da equivalência, com atalho para registrar o item escolhido
- `food-replace-dialog` — substituição de alimento
- `food-candidates-dialog` — escolha do melhor entre candidatos
- `food-calorie-swap-dialog` — troca por equivalente calórico
- `user/shared/food-text-dialog` — descrição da refeição por texto ou ditado
- `user/shared/food-batch-result-dialog` — revisão do que a IA identificou na foto ou na descrição, antes de gravar em lote

Todas as ações de IA do paciente saem do botão flutuante (*speed dial*) de `user-day`.

**Captura de mídia.** O registro por foto e por voz usa só APIs Web padrão, para o mesmo código servir ao navegador e à WebView do app (ver `arquitetura-alvo.md` §5.2):
- Foto: dois `<input type="file" accept="image/*">`, um com `capture="environment"` (câmera) e outro sem (galeria), porque o Android recente não oferece a câmera num seletor único. `shared/image-resize.ts` reduz o maior lado a 1 024 px e reexporta em JPEG antes do upload.
- Voz: `shared/audio-recorder.service.ts` encapsula `getUserMedia` + `MediaRecorder`, escolhe o formato suportado (WebM no Chrome/Android, MP4 no Safari/iOS) e libera o microfone em `cancel()`. Os diálogos dependem do serviço, não da API do navegador, para poderem ser testados com um gravador falso.
- `mediaDevices` só existe em contexto seguro (HTTPS ou `localhost`); para testar no celular, ver `demo-runbook.md` §10.

**Regra:** nunca chame a API da OpenAI diretamente do frontend. A chave de API só existe no backend.

---

## 11. Testes

- Toda criação de componente/serviço deve incluir o `*.spec.ts` correspondente.
- Use `TestBed.configureTestingModule` com os providers/imports necessários.
- Para serviços HTTP, use `HttpTestingController`.
- Rodar um spec específico: `ng test --include="**/user-day/**"`.

---

## 12. Lint

Antes de abrir PR:
```bash
ng lint
```

Não suprima erros do ESLint com `// eslint-disable-next-line` exceto quando houver justificativa documentada em comentário acima da diretiva.

---

## 13. Commits e PRs

- Nome do branch: `feat/<contexto>`, `fix/<contexto>`, `refactor/<contexto>`.
- Mensagem de commit no imperativo, descrevendo a mudança ("Add", "Fix", "Refactor", "Improve").
- PRs devem ser pequenos e focados em uma única responsabilidade.
- Sempre rode `ng lint` e `ng test` antes de marcar como pronto para revisão.
