-- =============================================================================
-- 012 — Métricas das chamadas à IA no histórico
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/012-ai-call-metrics.sql
-- =============================================================================

-- Cada interação passa a guardar como a resposta da IA foi obtida: o modelo que
-- respondeu, a versão dos prompts (ai.PromptVersion), os tokens cobrados
-- (somando as retentativas), a latência da primeira tentativa até a última
-- resposta e o número de tentativas. As linhas antigas ficam com NULL.
ALTER TABLE nutritiouz.UserAiHistory
    ADD COLUMN model            varchar(64) NULL AFTER chosen_item_index,
    ADD COLUMN prompt_version   varchar(32) NULL AFTER model,
    ADD COLUMN input_tokens     int         NULL AFTER prompt_version,
    ADD COLUMN output_tokens    int         NULL AFTER input_tokens,
    ADD COLUMN reasoning_tokens int         NULL AFTER output_tokens,
    ADD COLUMN latency_ms       int         NULL AFTER reasoning_tokens,
    ADD COLUMN attempts         tinyint     NULL AFTER latency_ms;

-- O rascunho do registro por foto ou descrição guarda as mesmas métricas até o
-- paciente salvar a revisão, quando elas passam ao histórico.
ALTER TABLE nutritiouz.UserAiDraft
    ADD COLUMN model            varchar(64) NULL AFTER output,
    ADD COLUMN prompt_version   varchar(32) NULL AFTER model,
    ADD COLUMN input_tokens     int         NULL AFTER prompt_version,
    ADD COLUMN output_tokens    int         NULL AFTER input_tokens,
    ADD COLUMN reasoning_tokens int         NULL AFTER output_tokens,
    ADD COLUMN latency_ms       int         NULL AFTER reasoning_tokens,
    ADD COLUMN attempts         tinyint     NULL AFTER latency_ms;
