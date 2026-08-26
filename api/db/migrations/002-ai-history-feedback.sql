-- =============================================================================
-- 002 — Feedback do nutricionista sobre as interações com a IA
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/002-ai-history-feedback.sql
-- =============================================================================

-- Uma linha por (interação de IA, nutricionista). O índice único é o que garante
-- de fato a unicidade sob concorrência — a checagem no handler é só para dar uma
-- mensagem de erro melhor.
--
-- read_at NULL significa "o paciente ainda não leu". Editar o feedback zera essa
-- coluna, e é por isso que o badge do paciente reaparece depois de uma correção.
CREATE TABLE nutritiouz.AiHistoryFeedback (
    id              int      NOT NULL AUTO_INCREMENT,
    ai_history_id   int      NOT NULL,
    nutritionist_id int      NOT NULL,
    rating          tinyint  NULL,
    comment         text     NULL,
    read_at         datetime NULL,
    created_at      datetime NOT NULL,
    updated_at      datetime NOT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY unique_feedback_per_interaction (ai_history_id, nutritionist_id),
    FOREIGN KEY (ai_history_id) REFERENCES UserAiHistory(id) ON DELETE CASCADE,
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    INDEX idx_ahf_nutritionist (nutritionist_id)
);
