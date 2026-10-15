-- =============================================================================
-- 007 — Substituições entre alimentos prescritos ao paciente
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/007-patient-food-substitutions.sql
-- =============================================================================

-- O nutricionista liga alimentos que prescreveu ao paciente como substituíveis
-- entre si (ex.: carne <-> peixe). A ligação é de mão dupla e é gravada nos dois
-- sentidos, na mesma transação. Vale só para este paciente.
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
