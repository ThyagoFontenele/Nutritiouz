-- =============================================================================
-- 009 — Quando o nutricionista viu o histórico de IA do paciente pela última vez
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/009-ai-history-seen.sql
-- =============================================================================

-- Interações com a IA criadas depois deste momento contam como novas no badge
-- da listagem de pacientes e da aba Histórico de IA. NULL = o nutricionista
-- nunca abriu a aba, então todo o histórico conta como novo. Fica no vínculo
-- porque é por par e deve sumir junto com ele.
ALTER TABLE nutritiouz.NutritionistPatient
    ADD COLUMN ai_history_seen_at datetime NULL AFTER created_at;
