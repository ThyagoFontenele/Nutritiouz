-- =============================================================================
-- 004 — Peso decimal e histórico de peso do paciente
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/004-user-weight-history.sql
-- =============================================================================

-- O perfil aceita uma casa decimal (83,5 kg); com int o payload era recusado.
-- Alargar int para decimal(5,1) não perde nenhum valor existente.
ALTER TABLE nutritiouz.User MODIFY weight decimal(5,1) NOT NULL;

-- Um registro por alteração de peso. `source`: 1 = peso inicial (cadastro ou
-- esta carga), 2 = alteração feita pelo paciente — só esta conta para a trava
-- de uma alteração a cada 7 dias.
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

-- Ponto de partida do gráfico para quem já tem conta. A data é a da migração, e
-- não a do cadastro: o peso atual pode ter sido editado depois, sem registro.
INSERT INTO nutritiouz.UserWeightHistory (user_id, weight, source, created_at)
SELECT id, weight, 1, UTC_TIMESTAMP()
FROM nutritiouz.User;
