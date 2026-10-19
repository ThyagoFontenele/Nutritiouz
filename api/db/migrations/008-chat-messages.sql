-- =============================================================================
-- 008 — Chat entre nutricionista e paciente
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/008-chat-messages.sql
-- =============================================================================

-- Mensagens livres entre nutricionista e paciente. O feedback sobre a IA
-- continua em AiHistoryFeedback; a timeline do chat junta as duas tabelas.
-- Sem FK para NutritionistPatient de propósito: as mensagens sobrevivem ao
-- desvínculo e ficam inacessíveis, pois toda leitura exige o vínculo ativo.
-- text e não nvarchar: nvarchar no MySQL 8 é utf8mb3 e não guarda emoji.
CREATE TABLE nutritiouz.ChatMessage (
    id              int      NOT NULL AUTO_INCREMENT,
    nutritionist_id int      NOT NULL,
    patient_id      int      NOT NULL,
    -- sender: 1=paciente 2=nutricionista
    sender          tinyint  NOT NULL,
    body            text     NOT NULL,
    -- NULL = o destinatário ainda não leu. Só alimenta o badge de quem lê:
    -- não há recibo de leitura para quem enviou.
    read_at         datetime NULL,
    created_at      datetime NOT NULL,
    -- Maior que created_at = mensagem editada.
    updated_at      datetime NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (nutritionist_id) REFERENCES Nutritionist(id) ON DELETE CASCADE,
    FOREIGN KEY (patient_id) REFERENCES User(id) ON DELETE CASCADE,
    -- Toda leitura filtra pelo par e ordena por data: um índice cobre lista e contagem.
    INDEX idx_cm_pair_created (nutritionist_id, patient_id, created_at)
);
