-- =============================================================================
-- 011 — Rascunho do registro por foto e por descrição
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/011-ai-drafts.sql
-- =============================================================================

-- Análise da IA (foto ou descrição) que espera o paciente salvar o resultado.
-- Ao salvar, vira uma linha de UserAiHistory (type 4 = foto, 5 = descrição) e
-- sai daqui; se ele descartar, fica até expirar (24h, apagada na próxima
-- análise dele). Fica fora de UserAiHistory para nenhuma consulta do histórico,
-- dos badges ou do chat precisar filtrar o que ainda não foi salvo.
CREATE TABLE nutritiouz.UserAiDraft (
    id         int      NOT NULL AUTO_INCREMENT,
    user_id    int      NOT NULL,
    type       tinyint  NOT NULL,
    input      text     NOT NULL,
    output     text     NOT NULL,
    created_at datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id) ON DELETE CASCADE,
    INDEX idx_uad_user_created (user_id, created_at)
);
