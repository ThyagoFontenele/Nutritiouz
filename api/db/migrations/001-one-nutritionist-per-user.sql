-- =============================================================================
-- 001 — Um usuário só pode ter um nutricionista
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/001-one-nutritionist-per-user.sql
-- =============================================================================

-- 1) Pré-checagem: precisa retornar 0 linhas. Se retornar algo, existem
--    usuários vinculados a mais de um nutricionista e é preciso decidir
--    qual vínculo manter antes de criar o índice (o ALTER abaixo falharia
--    com "Duplicate entry ... for key 'unique_patient_nutritionist'").
SELECT user_id, COUNT(*) AS vinculos
FROM nutritiouz.NutritionistPatient
GROUP BY user_id
HAVING vinculos > 1;

-- 1a) Se a consulta acima retornar linhas, esta é a limpeza sugerida:
--     mantém o vínculo mais antigo de cada usuário e remove os demais.
--     Revise o resultado antes de executar.
--
-- DELETE np FROM nutritiouz.NutritionistPatient np
-- JOIN (
--     SELECT user_id, MIN(created_at) AS keep_at
--     FROM nutritiouz.NutritionistPatient
--     GROUP BY user_id
-- ) k ON k.user_id = np.user_id AND np.created_at > k.keep_at;

-- 2) A constraint.
ALTER TABLE nutritiouz.NutritionistPatient
    ADD UNIQUE KEY unique_patient_nutritionist (user_id);
