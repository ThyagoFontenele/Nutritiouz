-- =============================================================================
-- 010 — Qual substituição sugerida pela IA o paciente escolheu
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/010-ai-history-chosen-item.sql
-- =============================================================================

-- Índice (base 0) do item do `output` que o paciente clicou, na ordem em que a
-- IA devolveu. Só a substituição (type=2) grava; NULL = nenhum escolhido. O
-- card do item ganha borda verde e o rótulo "Escolhido pelo paciente" nas duas
-- telas que mostram a interação.
ALTER TABLE nutritiouz.UserAiHistory
    ADD COLUMN chosen_item_index tinyint NULL AFTER output;
