-- =============================================================================
-- 003 — Tags de tipo de refeição por alimento
-- =============================================================================
-- `tables.sql` é o schema canônico e só roda no init do container (volume
-- db_data vazio). Este arquivo aplica a mesma alteração em bancos que já
-- existem — rode manualmente antes de subir o código novo.
--
--   mysql -h <host> -u <user> -p nutritiouz < api/db/migrations/003-food-meal-type-tags.sql
-- =============================================================================

-- Bridge N-N entre UserFood e o enum MealType (1=Café, 2=Almoço, 3=Lanche,
-- 4=Jantar). A PK composta impede tags duplicadas por alimento; o ON DELETE
-- CASCADE limpa as tags junto do UserFood removido.
CREATE TABLE nutritiouz.FoodMealType (
    food_id   int     NOT NULL,
    meal_type tinyint NOT NULL,
    PRIMARY KEY (food_id, meal_type),
    FOREIGN KEY (food_id) REFERENCES UserFood(id) ON DELETE CASCADE
);
