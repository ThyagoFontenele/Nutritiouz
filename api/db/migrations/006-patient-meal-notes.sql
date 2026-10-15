-- =============================================================================
-- 006 — Anotações do nutricionista por refeição
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/006-patient-meal-notes.sql
-- =============================================================================

-- Como o paciente deve montar cada refeição (1=Café, 2=Almoço, 3=Lanche,
-- 4=Jantar), texto livre do nutricionista, no máximo uma por tipo. Refeição sem
-- linha aqui = sem anotação. Independe do limite de calorias da refeição.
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
