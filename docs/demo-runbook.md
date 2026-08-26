# Demo Runbook — Nutritiouz MVP

Passo a passo para subir o Nutritiouz do zero e conduzir a apresentação do MVP.
**Branch de referência: `main`** (contém todo o escopo, incluindo consulta com resumo por
IA e histórico de uso de IA do paciente).

---

## 1. Pré-requisitos

- Docker + Docker Compose
- Go 1.23+
- Node.js + Angular CLI (`npm i -g @angular/cli`)
- **Chave da OpenAI válida** (as funções de IA são o diferencial do produto)

---

## 2. Configurar variáveis de ambiente

```bash
cp api/.env.example api/.env
```

Edite `api/.env` e confirme/preencha:

| Variável | Valor para o demo local | Observação |
|---|---|---|
| `DB_HOST` | `localhost` | |
| `DB_PORT` | `3306` | |
| `DB_USER` | `Nutritiouz` | deve bater com o docker-compose |
| `DB_PASS` | `nutritiouz123` | idem |
| `DB_NAME` | `nutritiouz` | idem |
| `JWT_SECRET` | (qualquer segredo longo) | |
| `FRONTEND_ORIGIN` | `http://localhost:4200` | **exato**, sem `/` no fim |
| `OPENAI_KEY` | `sk-...` | **crítico** — sem isso, IA falha |

> ⚠️ **Atenção 1 — nome da variável de IA:** o código lê **`OPENAI_KEY`**
> (`api/ai/client.go`), e **não** `OPENAI_API_KEY`. Se usar o nome errado, todas as
> funções de IA respondem "AI service unavailable".
>
> ⚠️ **Atenção 2 — CORS:** com `AllowCredentials=true`, `FRONTEND_ORIGIN` não pode ser
> `*` e precisa casar exatamente com a URL do frontend, ou o navegador bloqueia o login.

---

## 3. Subir banco (schema + seed automáticos)

```bash
docker-compose up -d
```

Na **primeira** subida (volume vazio), o MySQL executa automaticamente, em ordem:
1. `api/db/tables.sql` → cria as 10 tabelas
2. `api/db/seed.sql` → popula o cenário de demonstração

> Não há `AutoMigrate` no backend nem execução de SQL pela aplicação: a criação das
> tabelas depende exclusivamente destes init-scripts do container.

**Para recriar/re-semear** (ex.: rodou o demo e quer estado limpo):

```bash
docker-compose down -v && docker-compose up -d
```

Conferir que subiu:

```bash
docker exec -it nutritiouz_db mysql -uNutritiouz -pnutritiouz123 nutritiouz \
  -e "SELECT (SELECT COUNT(*) FROM User) AS users, (SELECT COUNT(*) FROM Consultation) AS consultas, (SELECT COUNT(*) FROM UserAiHistory) AS ia;"
```

---

## 4. Subir backend

```bash
cd api
go run main.go        # escuta em :8080
```

Sem erros de conexão/env = pronto.

---

## 5. Subir frontend

```bash
cd frontend
npm install           # primeira vez
ng serve              # http://localhost:4200
```

---

## 6. Credenciais do seed

Senha de **todos**: definida no seed (`seed.sql`, variável `@pwd`).

| Papel | E-mail | Para demonstrar |
|---|---|---|
| Nutricionista | `nutri@demo.com` | lista de pacientes, prescrição, histórico de IA, consultas |
| Paciente (com dados) | `joao@demo.com` | diário, dashboard 7/30 dias, funções de IA |
| Paciente (vazio) | `maria@demo.com` | lista de pacientes não-vazia |
| Usuário (não vinculado) | `carlos@demo.com` | aceitar convite pendente ao vivo |

---

## 7. Roteiro de apresentação

### Fluxo do usuário/paciente (login: `joao@demo.com`)
1. **Diário do dia** — refeições já registradas (café/almoço/jantar), anel de calorias e macros.
2. **Adicionar alimento** — buscar um alimento e usar **IA → cálculo de macros** (`/ai/food/macro`).
3. **Funções de IA** (botão IA):
   - **Sugestão** do melhor alimento (`/ai/food/suggestion`)
   - **Substituição** de um alimento (`/ai/food/replace`)
   - **Equivalência calórica** (`/ai/food/swap`)
4. **Dashboard** — gráfico dos últimos 7/30 dias, médias e estimativa de progresso.

### Fluxo do nutricionista (login: `nutri@demo.com`)
5. **Lista de pacientes** → abrir **João**.
6. **Card de resumo de consulta** (resumo gerado por IA da última consulta).
7. Aba **Alimentos** — alimentos prescritos (CRUD).
8. Aba **Histórico de IA** — o que o paciente consultou na IA (transparência para o nutri).
9. **Feedback na aba de IA** — concordar/discordar e comentar uma interação. Mostrar que trocar
   de concordo para discordo é um clique só, e que tirar a avaliação de um item sem comentário
   apaga o feedback (o item desaparece da tela do paciente).
10. **Consultas** — abrir a finalizada (com **resumo por IA**) e criar/finalizar uma nova.
11. **Convite** — mostrar o envio; e, em outra aba logado como `carlos@demo.com`, **aceitar** o
    convite pendente para vê-lo virar paciente.

### Fechando o ciclo (volte para o paciente `joao@demo.com`)
12. **Badge abaixo do ícone do nutricionista** na barra superior — o seed já entra com
    feedback não lido, e o passo 9 acrescenta mais um.
13. **Tela de feedback** — o que o nutri achou de cada resposta da IA, em ordem cronológica.
    Voltar e mostrar que o badge sumiu, inclusive depois de recarregar o app.
    Só aparecem interações que receberam feedback.

### Diferencial a enfatizar
Integração nativa **nutricionista + IA voltada ao paciente** numa só plataforma — a IA apoia
diretamente o paciente (macros/substituições/equivalências) **e** dá ao nutricionista resumo de
consulta por IA e visibilidade do uso de IA do paciente. O feedback fecha esse ciclo: a
supervisão profissional sobre a IA volta ao paciente pelo mesmo canal em que a recomendação
foi dada, e não fica só no lado do nutri.

---

## 8. Precisão do discurso (o que é / não é entregue)

**Entregue (pode apresentar como pronto):** diário alimentar, cálculo/substituição/sugestão/
equivalência por IA, dashboard, cadastro/login (usuário e nutri), convite de paciente,
prescrição de alimentos, consulta com resumo por IA, histórico de IA do paciente, feedback do
nutricionista sobre as interações com a IA (com aviso e tela de leitura no lado do paciente).

**Descrever com cuidado:**
- "Plano alimentar" = **lista de alimentos prescritos** por paciente, não um plano de refeições
  estruturado.
- Dashboard usa `caloriesBurned` como meta diária e estima variação de peso por 7700 kcal/kg — é
  uma **aproximação** para demonstração.
- O **histórico de IA não inclui o cálculo de macros** (`GetFoodMacroHandler` não grava histórico;
  apenas sugestão/substituição/equivalência são registradas) — logo, macro não recebe feedback.
- A tela de feedback do paciente é **somente leitura**. Não é um chat: o paciente não responde.
  Chamá-la de "conversa" na apresentação gera a expectativa errada.

**Trabalhos futuros (NÃO apresentar como pronto):** registro por voz/PLN, receitas inteligentes
por IA, gamificação, conversa livre entre paciente e nutricionista, interpretação de exames,
consultas remotas integradas, pagamento ao nutri, app mobile nativo.

---

## 9. Troubleshooting rápido

| Sintoma | Causa provável | Correção |
|---|---|---|
| Toda query falha / tabela não existe | init-scripts não rodaram (volume já existia) | `docker-compose down -v && docker-compose up -d` |
| Login retorna 401 com a senha certa | hash do seed inválido | conferir `@pwd` no `seed.sql` (bcrypt, 60 chars) |
| Login não completa no browser | CORS/cookie | `FRONTEND_ORIGIN` exato = `http://localhost:4200` |
| IA responde "unavailable" | chave ausente/errada | definir **`OPENAI_KEY`** (não `OPENAI_API_KEY`) no `.env` |
| Telas vazias | banco sem seed | verificar execução do `02-seed.sql` (seção 3) |
