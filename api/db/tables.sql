CREATE TABLE nutritiouz.User (
    id              int           NOT NULL AUTO_INCREMENT,
    name            nvarchar(256) NOT NULL,
    email           nvarchar(256) NOT NULL,
    password        nvarchar(256) NOT NULL,
    height          int           NOT NULL,
    weight          decimal(5,1)  NOT NULL,
    calories_burned int           NOT NULL,
    activity_level  tinyint       NOT NULL,
    gender          tinyint       NOT NULL,
    goal            tinyint       NOT NULL,
    diet_type       tinyint       NOT NULL,
    allergies       nvarchar(999) NULL,
    country         nvarchar(99)  NOT NULL,
    birth_date      datetime      NOT NULL,
    created_at      datetime      NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_email (email)
);

CREATE TABLE nutritiouz.UserFood (
    id          int           NOT NULL AUTO_INCREMENT,
    name        nvarchar(256) NOT NULL,
    weight      int           NOT NULL,
    calories    int           NOT NULL,
    protein     int           NOT NULL,
    carbs       int           NOT NULL,
    fats        int           NOT NULL,
    created_by  int           NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    INDEX idx_created_by (created_by)
);

-- Tags de refeição de um alimento (café, almoço, lanche, jantar). O nutricionista
-- as define ao prescrever; ordenam o registro em lote do paciente sem restringi-lo.
CREATE TABLE nutritiouz.FoodMealType (
    food_id   int     NOT NULL,
    meal_type tinyint NOT NULL,
    PRIMARY KEY (food_id, meal_type),
    FOREIGN KEY (food_id) REFERENCES UserFood(id) ON DELETE CASCADE
);

CREATE TABLE nutritiouz.UserDayMeal (
    id          int           NOT NULL AUTO_INCREMENT,
    type        tinyint       NOT NULL,
    user_id     int           NOT NULL,
    day         date          NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE,
    UNIQUE KEY unique_user_day_type (user_id, day, type)
);

CREATE TABLE nutritiouz.MealFood (
    meal_id     int           NOT NULL,
    food_id     int           NOT NULL,
    quantity    int           NOT NULL,
    PRIMARY KEY (meal_id, food_id),
    FOREIGN KEY (meal_id) REFERENCES UserDayMeal(id) ON DELETE CASCADE,
    FOREIGN KEY (food_id) REFERENCES UserFood(id)
);

CREATE TABLE nutritiouz.UserAiHistory (
    id           int      NOT NULL AUTO_INCREMENT,
    user_id      int      NOT NULL,
    type         tinyint  NOT NULL,
    input        text     NOT NULL,
    user_context text     NULL,
    output       text     NOT NULL,
    -- Índice (base 0) do item do output que o paciente escolheu (só type=2).
    -- NULL = nenhum escolhido.
    chosen_item_index tinyint NULL,
    -- Métricas da chamada à IA (NULL nas interações anteriores à migração 012):
    -- modelo que respondeu, versão dos prompts (ai.PromptVersion), tokens
    -- cobrados somando as retentativas, latência da primeira tentativa até a
    -- última resposta e número de tentativas.
    model            varchar(64) NULL,
    prompt_version   varchar(32) NULL,
    input_tokens     int         NULL,
    output_tokens    int         NULL,
    reasoning_tokens int         NULL,
    latency_ms       int         NULL,
    attempts         tinyint     NULL,
    created_at   datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE,
    INDEX idx_uah_user_created (user_id, created_at)
);

-- Análise da IA (registro por foto ou por descrição) que espera o paciente
-- salvar o resultado. Ao salvar, vira uma linha de UserAiHistory (type 4 =
-- foto, 5 = descrição) e sai daqui; se ele descartar, expira em 24h.
CREATE TABLE nutritiouz.UserAiDraft (
    id         int      NOT NULL AUTO_INCREMENT,
    user_id    int      NOT NULL,
    type       tinyint  NOT NULL,
    input      text     NOT NULL,
    output     text     NOT NULL,
    -- Métricas da análise; passam ao UserAiHistory quando o paciente salva.
    model            varchar(64) NULL,
    prompt_version   varchar(32) NULL,
    input_tokens     int         NULL,
    output_tokens    int         NULL,
    reasoning_tokens int         NULL,
    latency_ms       int         NULL,
    attempts         tinyint     NULL,
    created_at datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE,
    INDEX idx_uad_user_created (user_id, created_at)
);

-- Histórico de peso do paciente, no máximo um registro por dia.
-- source: 1 = peso inicial (cadastro), 2 = alteração feita pelo paciente.
CREATE TABLE nutritiouz.UserWeightHistory (
    id         int          NOT NULL AUTO_INCREMENT,
    user_id    int          NOT NULL,
    weight     decimal(5,1) NOT NULL,
    source     tinyint      NOT NULL,
    created_at datetime     NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE,
    INDEX idx_uwh_user_created (user_id, created_at)
);

CREATE TABLE nutritiouz.Nutritionist (
    id          int           NOT NULL AUTO_INCREMENT,
    name        nvarchar(256) NOT NULL,
    email       nvarchar(256) NOT NULL,
    password    nvarchar(256) NOT NULL,
    phone       nvarchar(20)  NOT NULL,
    crn         nvarchar(20)  NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_nutritionist_email (email),
    UNIQUE KEY unique_nutritionist_crn (crn)
);

CREATE TABLE nutritiouz.NutritionistPatient (
    nutritionist_id int      NOT NULL,
    user_id         int      NOT NULL,
    created_at      datetime NOT NULL,
    -- Última vez que o nutricionista abriu a aba Histórico de IA deste
    -- paciente. Interações depois disso contam como novas no badge; NULL =
    -- nunca abriu, todo o histórico conta como novo.
    ai_history_seen_at datetime NULL,
    PRIMARY KEY (nutritionist_id, user_id),
    -- Um nutricionista tem N pacientes, mas um usuário tem no máximo 1
    -- nutricionista: user_id precisa ser único na tabela inteira.
    UNIQUE KEY unique_patient_nutritionist (user_id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE
);

CREATE TABLE nutritiouz.PatientInvite (
    id              int           NOT NULL AUTO_INCREMENT,
    nutritionist_id int           NOT NULL,
    user_email      nvarchar(256) NOT NULL,
    status          tinyint       NOT NULL DEFAULT 1,
    created_at      datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    INDEX idx_invite_email_status (user_email, status)
);

CREATE TABLE nutritiouz.NutritionistPatientFood (
    id              int      NOT NULL AUTO_INCREMENT,
    nutritionist_id int      NOT NULL,
    patient_id      int      NOT NULL,
    food_id         int      NOT NULL,
    created_at      datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (food_id) REFERENCES UserFood(id) ON DELETE CASCADE,
    INDEX idx_npf_nutritionist (nutritionist_id),
    INDEX idx_npf_patient (patient_id),
    INDEX idx_npf_food (food_id)
);

CREATE TABLE nutritiouz.Consultation (
    id                int            NOT NULL AUTO_INCREMENT,
    nutritionist_id   int            NOT NULL,
    patient_id        int            NOT NULL,
    status            tinyint        NOT NULL DEFAULT 1,
    title             nvarchar(256)  NOT NULL,
    notes             text           NULL,
    observations      text           NULL,
    next_steps        text           NULL,
    weight            int            NOT NULL DEFAULT 0,
    measurements      nvarchar(999)  NULL,
    ai_summary        text           NULL,
    consultation_date datetime       NOT NULL,
    created_at        datetime       NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    INDEX idx_consultation_patient (patient_id),
    INDEX idx_consultation_latest (nutritionist_id, patient_id, status, consultation_date)
);

CREATE TABLE nutritiouz.AiHistoryFeedback (
    id              int      NOT NULL AUTO_INCREMENT,
    ai_history_id   int      NOT NULL,
    nutritionist_id int      NOT NULL,
    -- rating: 1=like 2=dislike. NULL = sem avaliação (só comentário).
    rating          tinyint  NULL,
    -- text e não nvarchar: nvarchar no MySQL 8 é utf8mb3 e não guarda emoji.
    comment         text     NULL,
    -- NULL = o paciente ainda não leu. Editar o feedback volta a NULL.
    read_at         datetime NULL,
    created_at      datetime NOT NULL,
    updated_at      datetime NOT NULL,
    PRIMARY KEY (id),
    -- No máximo um feedback por nutricionista e interação. É o índice, não a
    -- checagem no handler, que garante isso sob concorrência.
    UNIQUE KEY unique_feedback_per_interaction (ai_history_id, nutritionist_id),
    FOREIGN KEY (ai_history_id) REFERENCES UserAiHistory(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    INDEX idx_ahf_nutritionist (nutritionist_id)
);

-- Valores diários de macronutrientes definidos pelo nutricionista, uma linha
-- por paciente. NULL = não definido (o app esconde). O limite de calorias do dia
-- não é gravado: é a soma dos limites das quatro refeições.
CREATE TABLE nutritiouz.PatientNutritionGoal (
    patient_id      int      NOT NULL,
    nutritionist_id int      NOT NULL,
    protein         int      NULL,
    carbs           int      NULL,
    fats            int      NULL,
    updated_at      datetime NOT NULL,
    PRIMARY KEY (patient_id),
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE
);

-- Limite de kcal por refeição do paciente, no máximo um por tipo de refeição.
-- Com as quatro preenchidas, a soma vira o limite de calorias do dia.
CREATE TABLE nutritiouz.PatientMealCalorieGoal (
    patient_id      int     NOT NULL,
    meal_type       tinyint NOT NULL,
    nutritionist_id int     NOT NULL,
    calories        int     NOT NULL,
    PRIMARY KEY (patient_id, meal_type),
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE
);

-- Anotação do nutricionista sobre como montar cada refeição do paciente (ex.:
-- "100g de proteína; 60g de arroz ou macarrão"), no máximo uma por tipo de
-- refeição. Refeição sem linha = sem anotação. Independe do limite de calorias.
-- text e não nvarchar: nvarchar no MySQL 8 é utf8mb3 e não guarda emoji.
CREATE TABLE nutritiouz.PatientMealNote (
    patient_id      int      NOT NULL,
    meal_type       tinyint  NOT NULL,
    nutritionist_id int      NOT NULL,
    notes           text     NOT NULL,
    updated_at      datetime NOT NULL,
    PRIMARY KEY (patient_id, meal_type),
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE
);

-- Substituições entre alimentos prescritos ao paciente (ex.: carne <-> peixe).
-- A ligação é de mão dupla e é gravada nos dois sentidos, na mesma transação:
-- ler as substituições de um alimento é só filtrar por food_id. Vale só para
-- este paciente, mesmo que o alimento apareça para outro.
CREATE TABLE nutritiouz.PatientFoodSubstitution (
    patient_id      int      NOT NULL,
    food_id         int      NOT NULL,
    substitute_id   int      NOT NULL,
    nutritionist_id int      NOT NULL,
    created_at      datetime NOT NULL,
    PRIMARY KEY (patient_id, food_id, substitute_id),
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (food_id) REFERENCES UserFood(id) ON DELETE CASCADE,
    FOREIGN KEY (substitute_id) REFERENCES UserFood(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE
);

-- Mensagens livres entre nutricionista e paciente. O feedback sobre a IA
-- continua em AiHistoryFeedback; a timeline do chat junta as duas tabelas.
-- Sem FK para NutritionistPatient de propósito: as mensagens sobrevivem ao
-- desvínculo e ficam inacessíveis, pois toda leitura exige o vínculo ativo.
-- text e não nvarchar: nvarchar no MySQL 8 é utf8mb3 e não guarda emoji.
CREATE TABLE nutritiouz.ChatMessage (
    id              int      NOT NULL AUTO_INCREMENT,
    nutritionist_id int      NOT NULL,
    patient_id      int      NOT NULL,
    -- sender: 1=paciente 2=nutricionista
    sender          tinyint  NOT NULL,
    body            text     NOT NULL,
    -- NULL = o destinatário ainda não leu. Só alimenta o badge de quem lê:
    -- não há recibo de leitura para quem enviou.
    read_at         datetime NULL,
    created_at      datetime NOT NULL,
    -- Maior que created_at = mensagem editada.
    updated_at      datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    -- Toda leitura filtra pelo par e ordena por data: um índice cobre lista e contagem.
    INDEX idx_cm_pair_created (nutritionist_id, patient_id, created_at)
);