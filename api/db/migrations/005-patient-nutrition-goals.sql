-- =============================================================================
-- 005 — Limites do nutricionista: kcal por refeição e macros do dia
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/005-patient-nutrition-goals.sql
-- =============================================================================

-- Valores diários de macronutrientes, uma linha por paciente. Toda coluna é
-- opcional: NULL quer dizer que o nutricionista não definiu aquele valor e o
-- app o esconde. O limite de calorias do dia não é gravado: é a soma dos
-- limites das quatro refeições (PatientMealCalorieGoal).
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

-- Limite de kcal por refeição (1=Café, 2=Almoço, 3=Lanche, 4=Jantar), no
-- máximo um por tipo. Refeição sem linha aqui = sem limite. Com as quatro
-- preenchidas, a soma vira o limite do dia, no lugar de User.calories_burned.
CREATE TABLE nutritiouz.PatientMealCalorieGoal (
    patient_id      int     NOT NULL,
    meal_type       tinyint NOT NULL,
    nutritionist_id int     NOT NULL,
    calories        int     NOT NULL,
    PRIMARY KEY (patient_id, meal_type),
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE
);
