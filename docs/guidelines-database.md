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
| `weight` | INT | kg |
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
Histórico de interações com a IA por usuário.

| Coluna | Tipo | Notas |
|---|---|---|
| `id` | INT, PK, AI | |
| `user_id` | INT, FK → `User.id` | ON DELETE CASCADE |
| `prompt` | NVARCHAR(4000) | |
| `result` | NVARCHAR(4000) | |
| `created_at` | DATETIME | |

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

**Cardinalidade: 1 nutricionista → N pacientes, 1 usuário → no máximo 1 nutricionista.**
O `UNIQUE KEY unique_patient_nutritionist (user_id)` é o que garante o lado "1"
— a PK composta sozinha só impede o par duplicado. A regra é reforçada no
código em `SendInviteHandler` e `RespondInviteHandler`
(`api/handler/patient-handler.go`), que respondem `409` em vez de deixar
estourar a violação de índice.

O vínculo é criado ao aceitar um convite e desfeito por
`DELETE /user/nutritionist` (paciente) ou `DELETE /nutritionist/patients/:id`
(nutricionista). Desvincular apaga junto as linhas de
`NutritionistPatientFood` daquele par; `Consultation` é preservada como
histórico.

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
