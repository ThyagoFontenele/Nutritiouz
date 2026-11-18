# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Layout

This is a monorepo with two independent runtimes:

- `frontend/` — Angular 21 SPA
- `api/` — Go 1.23 REST API (Gin + GORM + MySQL)
- `docker-compose.yml` — spins up a local MySQL 8 instance for development
- `docs/` — extended documentation (see [Reference Docs](#reference-docs))

## Reference Docs

For deeper guidance, consult these documents in `docs/` before making non-trivial changes:

- [`docs/guidelines-frontend.md`](docs/guidelines-frontend.md) — Angular conventions: folder layout, components, state (AppContext, UserMealStore), HTTP, guards, styling, testing, lint.
- [`docs/backend-architecture.md`](docs/backend-architecture.md) — Go/Gin/GORM architecture: request flow, layer responsibilities, full route table with middlewares, JWT/cookie auth, CORS, env vars, step-by-step for adding features.
- [`docs/guidelines-database.md`](docs/guidelines-database.md) — MySQL schema: all 19 tables with columns/FKs/indexes, ER diagram, enums, naming conventions, schema-evolution workflow.
- [`docs/arquitetura-alvo.md`](docs/arquitetura-alvo.md) — as-is analysis with evidence, target architecture (Web for nutritionist, Angular + Capacitor for the patient app, AWS), new RF/RNF/RE, ADRs and roadmap. Everything from section 4 on is a proposal, not implemented.

When a question is answered by one of these docs, prefer reading it over re-deriving the answer from the code.

---

## Frontend Commands

All commands must be run from the `frontend/` directory.

```bash
npm install          # install dependencies
ng serve             # dev server at http://localhost:4200
ng build             # production build → dist/nutritiouz/
ng build --watch --configuration development   # incremental build
ng test              # unit tests (Karma + Jasmine)
ng lint              # ESLint (angular-eslint + typescript-eslint)
```

Run a single test file: open `karma.conf.js` test run and filter by spec file name, or use `--include` pattern:
```bash
ng test --include="**/user-day/**"
```

---

## Backend Commands

All commands must be run from the `api/` directory.

```bash
go run main.go       # start server on :8080
go build -o Nutritiouz.exe .   # compile binary
go test ./...        # run all Go tests
```

Database is required before starting the backend. Start it with:
```bash
docker-compose up -d   # from the repo root
```

---

## Architecture

### Frontend

The app uses **Angular 21 standalone components** (no NgModules). Every component imports its own dependencies.

**Global state** lives in two places:
- `app/app-context.ts` — singleton holding session data (logged-in user/nutritionist, role, today's date) via `BehaviorSubject`. Read it anywhere with `AppContext.ready$`.
- `app/shared/user-meal.store.ts` — injectable signal-based store for the active day's meals. Computed signals expose totals (calories, protein, carbs, fats).

**HTTP** — `DefaultInterceptor` (`app/default-interceptor.ts`) adds `withCredentials: true` to every request so the JWT cookie is sent automatically. No Authorization header is needed in services.

**Authentication flow**: `SessionInfoService` runs on app startup (before any route activates) and populates `AppContext`. Three guards protect routes:
- `authGuard` — requires user session; redirects nutritionists to `/nutritionist/patients`
- `loginGuard` — blocks access to auth pages when already logged in
- `nutritionistGuard` — requires nutritionist role

**Two user roles** have entirely separate route trees and services:
- Regular users: `app/user/` (meal tracking, profile)
- Nutritionists: `app/nutritionist/` (patient list, patient detail with Perfil / Refeições / Histórico de IA tabs: the Refeições tab is only the plan's general settings, with non-expandable meal cards holding the nutritionist's calorie limits — "limite de calorias" in the UI, never "meta": kcal per meal, whose sum becomes the read-only daily limit (`dailyCalories`, computed in the backend only when all 4 meals have a limit) — plus daily macro values, which the patient sees in `user-day` and `user-dashboard` via `user/user-goals.service.ts`; and a free-text note per meal on how to build it (`shared/meal-note.ts`, saved one meal at a time), which the patient opens read-only from an icon on that meal's card in `user-day`. The prescribed foods live on their own screen, `patient-foods/` (`/nutritionist/patients/:id/foods`), opened from the Alimentos card in that tab: the full list with meal tags and a chip filter by meal; its back arrow returns to the Refeições tab via `?tab=meals`. Each food there also shows its substitutes — other foods prescribed to the same patient, linked both ways and per patient (`PatientFoodSubstitution`, `shared/food-substitution.ts`) — as removable chips plus an "Adicionar substituição" button whose dialog reuses `shared/food-select-list` (the patient's batch picker list, without the +/− steppers); the patient swaps a meal food for one of them from the `swap_horiz` button on its card in `user-day` (`user/shared/food-substitute-dialog`, keeping the portions))

**Telas compartilhadas entre paciente e nutricionista**: `user/user-dashboard` ("Consumo calórico" na UI, nunca "dashboard"; ícone `local_fire_department`) e `user/user-weight-history` ("Histórico de peso") servem aos dois papéis. O paciente as abre pelo menu `more_vert` do `user-day` (`/consumo-calorico`, `/historico-peso`). O nutricionista abre o consumo calórico pelo ícone na toolbar do `patient-meal-history` (`/nutritionist/patients/:id/meals/consumo-calorico`, o voltar retorna ao histórico de refeições) e o histórico de peso pelo botão em `patient-detail` (`/nutritionist/patients/:id/historico-peso`). As rotas do nutricionista levam `data: { patientOfNutritionist: true }`: o componente lê o paciente pelo `:id` via `NutritionistService` (`getPatientMealRange`, `getPatientWeightHistory`, `getPatient`, `getPatientGoals`), mostra o nome dele e fica somente leitura (sem "Atualizar peso").

**Chat nutricionista ↔ paciente**: the patient opens it from the `chat` icon in the `user-day` toolbar (red dot = unread nutritionist messages or AI feedback, `shared/chat/chat-notification.service.ts`) at `/chat-nutricionista` (`user/nutritionist-chat/`); the nutritionist from the `chat` button with an unread badge to the right of the patient's name in `patient-detail`, at `/nutritionist/patients/:id/chat` (`nutritionist/patient-chat/`). Both screens are thin wrappers over `shared/chat/` (`chat-thread` component + `injectChatSession`). The timeline, built by the backend, mixes free-text messages (`ChatMessage`; each side sends, edits and deletes only its own, up to 2000 chars, no replies/mentions) with the AI feedback the nutritionist gives in the Histórico de IA tab, which is still the only place to give it. Real time is SSE: `GET .../chat/stream` sends a payload-less `changed` event (in-memory hub in `api/chat/hub.go`) and the client refetches the whole timeline; `EventSource` sends the JWT cookie. No read receipts: `read_at` only feeds the reader's own badge. Messages survive unlinking (AI feedback does not) but stay unreachable without an active link.

**Nutritionist badges**: the patient list shows, per patient, red pills (`nutritionist/notification-pill`) for unread patient chat messages and for AI interactions newer than the last time the nutritionist opened that patient's Histórico de IA tab (`NutritionistPatient.ai_history_seen_at`, NULL = never opened); the same AI count sits on that tab's label in `patient-detail`, and opening the tab marks it seen. Counts come from `/nutritionist/notifications` and `/nutritionist/patients/:id/notifications`; a nutritionist-wide SSE channel, `/nutritionist/stream` (`chat.InboxKey`), fires when a patient uses the AI or touches the chat.

**AI features** are in `app/shared/ai.service.ts` and exposed through dialogs in `app/shared/` (food-ai-result, food-replace, food-candidates, food-calorie-swap) and `app/user/shared/` (food-text for typed/dictated meals, food-batch-result to review what the AI found in a photo or description). All patient AI actions start from the speed-dial FAB in `user-day`. Photo and text analyses enter the nutritionist's Histórico de IA (types 4/5) only when the patient saves the review: the backend keeps them in `UserAiDraft` and `POST /meal/food/batch/new` with `aiDraftId` promotes them. These call backend `/ai/*` endpoints backed by OpenAI (`gpt-6-luna` for text and vision — `ai.ChatModel`, reasoning off except `low` for the calorie equivalence — and `gpt-4o-mini-transcribe` for dictation). Photo and voice capture use only standard Web APIs (`<input capture>`, `MediaRecorder` in `shared/audio-recorder.service.ts`) so the same code runs in the browser and in a Capacitor WebView.

### Backend

Routes are defined in `router/routes.go` and registered in `router/router.go` (CORS configured here). All routes are grouped under `/api`.

Auth uses **JWT stored in an HTTP-only cookie** named `Authorization`. `middleware/requireAuth.go` validates the cookie and sets user context on the Gin context. Nutritionist endpoints use a separate middleware.

Folder roles:
- `handler/` — thin HTTP layer; validates input, calls services or DB directly
- `schemas/` — GORM models (User, Nutritionist, Meal, Food, PatientInvite, etc.)
- `ai/` — OpenAI client wrapper, prompt templates, retry logic
- `config/` — DB init, logger setup, env loading
- `db/` — raw SQL schema (`tables.sql`) and GORM table registration

### API Base URLs

| Environment | Value |
|---|---|
| Development | `http://localhost:8080/api` |
| Production | `/api` (same domain) |

Configured in `frontend/src/environments/environment.ts` and `environment.prod.ts`.

---

## TypeScript / Angular Conventions

- **Strict mode is fully enabled** (`strict`, `strictTemplates`, `strictInjectionParameters`, `strictInputAccessModifiers`). All types must be explicit.
- Styles are SCSS; global theming via Angular Material's azure-blue prebuilt theme + Tailwind CSS 4.
- Locale is `pt-BR` (Brazilian Portuguese) — date formatting and Material locale are set accordingly.
- Snackbar default duration is 2500 ms (set globally in `app.config.ts`).

## Go Conventions

- Go 1.23; standard `gofmt` formatting expected.
- Environment variables are loaded from `api/.env`; never hardcode secrets.
- There is no AutoMigrate: the schema is `db/tables.sql` (applied only on a fresh Docker volume) plus numbered, manually applied `db/migrations/NNN-*.sql`. Schema changes update the `schemas/` model, `db/tables.sql`, a new migration and, when useful for the demo, `db/seed.sql`.
