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
- [`docs/guidelines-database.md`](docs/guidelines-database.md) — MySQL schema: all 17 tables with columns/FKs/indexes, ER diagram, enums, naming conventions, schema-evolution workflow.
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

**AI features** are in `app/shared/ai.service.ts` and exposed through dialogs in `app/shared/` (food-ai-result, food-replace, food-candidates, food-calorie-swap) and `app/user/shared/` (food-text for typed/dictated meals, food-batch-result to review what the AI found in a photo or description). All patient AI actions start from the speed-dial FAB in `user-day`. These call backend `/ai/*` endpoints backed by OpenAI (`gpt-4.1-mini` for text and vision, `gpt-4o-mini-transcribe` for dictation). Photo and voice capture use only standard Web APIs (`<input capture>`, `MediaRecorder` in `shared/audio-recorder.service.ts`) so the same code runs in the browser and in a Capacitor WebView.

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
- GORM handles migrations; schema changes should update both `schemas/` models and `db/tables.sql`.
