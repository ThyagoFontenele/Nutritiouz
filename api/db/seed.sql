-- =============================================================================
-- Nutritiouz — dados de SEED para demonstração do MVP
-- =============================================================================
-- Roda automaticamente via docker-entrypoint-initdb.d (02-seed.sql), após o
-- 01-tables.sql, na PRIMEIRA subida do container (volume db_data vazio).
-- Para re-semear:  docker-compose down -v && docker-compose up -d
--
-- Datas de refeições/consultas são relativas a CURDATE(), então o dashboard
-- (últimos 7/30 dias) sempre mostra curva no dia da apresentação.
--
-- CREDENCIAIS (senha de todos: demo1234)
--   Nutricionista : nutri@demo.com
--   Paciente      : joao@demo.com    (com diário, IA e consultas)
--   Paciente      : maria@demo.com   (vinculada, sem dados — lista não-vazia)
--   Usuário       : carlos@demo.com  (NÃO vinculado — tem convite PENDENTE
--                                      para demonstrar o aceite ao vivo)
-- =============================================================================

-- Hash bcrypt de "demo1234" (gerado e validado com golang.org/x/crypto/bcrypt)
SET @pwd = '$2a$10$OmJBUuzLNPrET.jR4Rl//O5k8vYR9how3SRgFa.2LKfCpLeags252';

-- ---------------------------------------------------------------------------
-- Nutricionista
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.Nutritionist (id, name, email, password, phone, crn, created_at) VALUES
  (1, 'Dra. Ana Ribeiro', 'nutri@demo.com', @pwd, '(11) 98888-0001', 'CRN-3 12345', NOW());

-- ---------------------------------------------------------------------------
-- Usuários / pacientes
-- gender: 1=Masc 2=Fem | activity_level: 1-3 | goal: 1=Perder 2=Manter 3=Ganhar
-- diet_type: 1=Tradicional 2=Vegetariano 3=Vegano
-- calories_burned é usado pelo app como meta calórica diária.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.User
  (id, name, email, password, height, weight, calories_burned, activity_level, gender, goal, diet_type, allergies, country, birth_date, created_at) VALUES
  (1, 'João Silva',   'joao@demo.com',   @pwd, 178, 82, 2200, 2, 1, 1, 1, NULL,          'Brasil', '1994-05-12', NOW()),
  (2, 'Maria Souza',  'maria@demo.com',  @pwd, 165, 61, 1900, 2, 2, 2, 3, 'Lactose',     'Brasil', '1998-09-03', NOW()),
  (3, 'Carlos Lima',  'carlos@demo.com', @pwd, 182, 90, 2400, 3, 1, 1, 1, NULL,          'Brasil', '1990-01-20', NOW());

-- ---------------------------------------------------------------------------
-- Histórico de peso. source: 1=peso inicial 2=alteração do paciente.
-- João perde peso toda semana até chegar aos 82 kg do perfil.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.UserWeightHistory (user_id, weight, source, created_at) VALUES
  (1, 86.0, 1, NOW() - INTERVAL 56 DAY),
  (1, 85.4, 2, NOW() - INTERVAL 49 DAY),
  (1, 84.9, 2, NOW() - INTERVAL 42 DAY),
  (1, 84.6, 2, NOW() - INTERVAL 35 DAY),
  (1, 83.8, 2, NOW() - INTERVAL 28 DAY),
  (1, 83.5, 2, NOW() - INTERVAL 21 DAY),
  (1, 82.7, 2, NOW() - INTERVAL 14 DAY),
  (1, 82.0, 2, NOW() - INTERVAL 8 DAY),
  (2, 61.0, 1, NOW()),
  (3, 90.0, 1, NOW());

-- ---------------------------------------------------------------------------
-- Vínculo nutricionista ↔ pacientes (João e Maria). Carlos fica de fora.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.NutritionistPatient (nutritionist_id, user_id, created_at) VALUES
  (1, 1, NOW()),
  (1, 2, NOW());

-- ---------------------------------------------------------------------------
-- Convite PENDENTE para Carlos (demonstra o fluxo de aceite ao vivo).
-- status: 1=Pendente 2=Aceito 3=Recusado
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.PatientInvite (id, nutritionist_id, user_email, status, created_at) VALUES
  (1, 1, 'carlos@demo.com', 1, NOW());

-- ---------------------------------------------------------------------------
-- Alimentos do João (created_by = 1). Calorias/macros já são por porção;
-- o total do dia = SUM(calories * quantity), e usamos quantity = 1.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.UserFood (id, name, weight, calories, protein, carbs, fats, created_by, created_at) VALUES
  (1, 'Aveia com banana',            200, 320, 12, 50,  8, 1, NOW()),
  (2, 'Ovos mexidos',                150, 220, 16,  2, 16, 1, NOW()),
  (3, 'Arroz, feijão e frango',      400, 650, 45, 70, 18, 1, NOW()),
  (4, 'Salada com atum',             250, 300, 28, 10, 16, 1, NOW()),
  (5, 'Iogurte com granola',         180, 250, 12, 35,  7, 1, NOW()),
  (6, 'Salmão grelhado com legumes', 350, 520, 40, 20, 28, 1, NOW()),
  (7, 'Pão integral com queijo',     120, 280, 14, 30, 12, 1, NOW()),
  (8, 'Whey com leite',              300, 240, 30, 12,  6, 1, NOW());

-- ---------------------------------------------------------------------------
-- Diário do João nos últimos 7 dias (café=1, almoço=2, lanche=3, jantar=4).
-- UserDayMeal ids 1..21 (7 dias × 3 refeições). MealFood liga cada refeição
-- a um alimento (quantity=1). Totais ~1100–1470 kcal/dia — curva para o gráfico.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.UserDayMeal (id, type, user_id, day) VALUES
  ( 1, 1, 1, CURDATE()),                       ( 2, 2, 1, CURDATE()),                       ( 3, 4, 1, CURDATE()),
  ( 4, 1, 1, CURDATE() - INTERVAL 1 DAY),      ( 5, 2, 1, CURDATE() - INTERVAL 1 DAY),      ( 6, 4, 1, CURDATE() - INTERVAL 1 DAY),
  ( 7, 1, 1, CURDATE() - INTERVAL 2 DAY),      ( 8, 2, 1, CURDATE() - INTERVAL 2 DAY),      ( 9, 4, 1, CURDATE() - INTERVAL 2 DAY),
  (10, 1, 1, CURDATE() - INTERVAL 3 DAY),      (11, 2, 1, CURDATE() - INTERVAL 3 DAY),      (12, 4, 1, CURDATE() - INTERVAL 3 DAY),
  (13, 1, 1, CURDATE() - INTERVAL 4 DAY),      (14, 2, 1, CURDATE() - INTERVAL 4 DAY),      (15, 4, 1, CURDATE() - INTERVAL 4 DAY),
  (16, 1, 1, CURDATE() - INTERVAL 5 DAY),      (17, 2, 1, CURDATE() - INTERVAL 5 DAY),      (18, 4, 1, CURDATE() - INTERVAL 5 DAY),
  (19, 1, 1, CURDATE() - INTERVAL 6 DAY),      (20, 2, 1, CURDATE() - INTERVAL 6 DAY),      (21, 4, 1, CURDATE() - INTERVAL 6 DAY);

INSERT INTO nutritiouz.MealFood (meal_id, food_id, quantity) VALUES
  ( 1, 1, 1), ( 2, 3, 1), ( 3, 6, 1),   -- hoje
  ( 4, 2, 1), ( 5, 4, 1), ( 6, 3, 1),   -- -1
  ( 7, 5, 1), ( 8, 3, 1), ( 9, 4, 1),   -- -2
  (10, 7, 1), (11, 4, 1), (12, 6, 1),   -- -3
  (13, 1, 1), (14, 3, 1), (15, 4, 1),   -- -4
  (16, 2, 1), (17, 4, 1), (18, 6, 1),   -- -5
  (19, 5, 1), (20, 3, 1), (21, 3, 1);   -- -6

-- ---------------------------------------------------------------------------
-- Alimentos prescritos pelo nutri ao João (aba "Refeições" do paciente).
-- As tags de FoodMealType decidem em qual card de refeição cada um aparece.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.NutritionistPatientFood (id, nutritionist_id, patient_id, food_id, created_at) VALUES
  (1, 1, 1, 3, NOW()),
  (2, 1, 1, 4, NOW()),
  (3, 1, 1, 6, NOW());

INSERT INTO nutritiouz.FoodMealType (food_id, meal_type) VALUES
  (3, 2),
  (4, 2), (4, 4),
  (6, 4);

-- Substituições entre os alimentos prescritos ao João, gravadas nos dois
-- sentidos: a salada com atum troca pelo prato do almoço e pelo do jantar. No
-- app do paciente, os dois pratos de hoje ganham o botão de substituir.
INSERT INTO nutritiouz.PatientFoodSubstitution (patient_id, food_id, substitute_id, nutritionist_id, created_at) VALUES
  (1, 3, 4, 1, NOW()), (1, 4, 3, 1, NOW()),
  (1, 6, 4, 1, NOW()), (1, 4, 6, 1, NOW());

-- ---------------------------------------------------------------------------
-- Limites do nutri para o João: macros do dia e kcal de cada refeição. Com as
-- quatro refeições preenchidas, o limite do dia é a soma: 2000 kcal.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.PatientNutritionGoal (patient_id, nutritionist_id, protein, carbs, fats, updated_at) VALUES
  (1, 1, 140, 220, 60, NOW());

INSERT INTO nutritiouz.PatientMealCalorieGoal (patient_id, meal_type, nutritionist_id, calories) VALUES
  (1, 1, 1, 450),
  (1, 2, 1, 750),
  (1, 3, 1, 200),
  (1, 4, 1, 600);

-- ---------------------------------------------------------------------------
-- Anotações do nutri para o João: como montar o almoço e o jantar. No app do
-- paciente elas aparecem como um ícone no card da refeição.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.PatientMealNote (patient_id, meal_type, nutritionist_id, notes, updated_at) VALUES
  (1, 2, 1, '100g de proteína (frango, carne magra ou peixe);\n60g de arroz ou macarrão;\n50g de feijão;\nSalada à vontade.', NOW()),
  (1, 4, 1, '100g de proteína;\n80g de batata-doce ou mandioca;\nLegumes à vontade.', NOW());

-- ---------------------------------------------------------------------------
-- Histórico de uso de IA do João (aba "Histórico de IA" do paciente).
-- type: 1=Sugestão 2=Substituição 3=Equivalência calórica
--
-- input/output são texto (JSON) exatamente como o app grava: `input` é o corpo
-- da requisição (ReplaceFoodRequest, SuggestFoodRequest, CalorieEquivRequest),
-- `user_context` é o perfil montado por buildUserProfile, e `output` é a
-- resposta da IA no formato que ai/prompt.go exige. Se qualquer um desses
-- formatos mudar, mapAiHistoryRow devolve entrada em branco na tela.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.UserAiHistory (id, user_id, type, input, user_context, output, created_at) VALUES
  (1, 1, 1,
   '{"foods":["frango grelhado","arroz branco","brócolis"]}',
   '{"age":32,"weight_kg":82,"height_cm":178,"gender":"Masculino","activity_level":"Moderado","goal":"Perder peso","daily_calories_burned":2200,"allergies":""}',
   '{"suggestion":{"name":"Brócolis cozido","weight":150,"calories":51,"protein":4,"carbs":10,"fats":1,"reason":"Alto volume e fibra com pouca caloria, ajuda na saciedade."},"explanation":"Entre os candidatos, o brócolis entrega o maior volume por caloria, o que favorece o déficit calórico."}',
   NOW() - INTERVAL 4 DAY),
  (2, 1, 2,
   '{"food":{"name":"Arroz branco","weight":100,"calories":130,"protein":3,"carbs":28,"fats":0},"reason":"Quero algo com mais fibra no almoço"}',
   '{"age":32,"weight_kg":82,"height_cm":178,"gender":"Masculino","activity_level":"Moderado","goal":"Perder peso","daily_calories_burned":2200,"allergies":""}',
   '{"substitutions":[{"name":"Arroz integral","weight":100,"calories":124,"protein":3,"carbs":26,"fats":1,"reason":"Mesma base calórica com mais fibra."},{"name":"Quinoa cozida","weight":100,"calories":120,"protein":4,"carbs":21,"fats":2,"reason":"Mais proteína e índice glicêmico menor."}],"explanation":"As duas opções mantêm as calorias do prato e aumentam fibra e proteína."}',
   NOW() - INTERVAL 3 DAY),
  (3, 1, 3,
   '{"source_food":{"name":"Pão francês","weight_g":50,"calories":150},"target_food":"Tapioca"}',
   '{"age":32,"weight_kg":82,"height_cm":178,"gender":"Masculino","activity_level":"Moderado","goal":"Perder peso","daily_calories_burned":2200,"allergies":""}',
   '{"result":{"name":"Tapioca","weight":42,"calories":150,"protein":0,"carbs":37,"fats":0,"reason":"Equivalência feita por caloria."},"explanation":"Cerca de 42g de goma de tapioca equivalem em calorias a um pão francês de 50g."}',
   NOW() - INTERVAL 2 DAY),
  (4, 1, 1,
   '{"foods":["banana","maçã","abacate"]}',
   '{"age":32,"weight_kg":82,"height_cm":178,"gender":"Masculino","activity_level":"Moderado","goal":"Perder peso","daily_calories_burned":2200,"allergies":""}',
   '{"suggestion":{"name":"Maçã","weight":150,"calories":78,"protein":0,"carbs":21,"fats":0,"reason":"Menor densidade calórica entre as três."},"explanation":"A maçã tem menos calorias por porção e boa quantidade de fibra."}',
   NOW() - INTERVAL 1 DAY),
  (5, 1, 2,
   '{"food":{"name":"Refrigerante","weight":350,"calories":140,"protein":0,"carbs":37,"fats":0},"reason":"Quero cortar açúcar"}',
   '{"age":32,"weight_kg":82,"height_cm":178,"gender":"Masculino","activity_level":"Moderado","goal":"Perder peso","daily_calories_burned":2200,"allergies":""}',
   '{"substitutions":[{"name":"Água com gás e limão","weight":350,"calories":5,"protein":0,"carbs":1,"fats":0,"reason":"Praticamente sem calorias."}],"explanation":"A troca elimina quase todo o açúcar da bebida."}',
   NOW() - INTERVAL 6 HOUR);

-- ---------------------------------------------------------------------------
-- Feedback do nutricionista sobre as interações de IA do João.
-- rating: 1=like 2=dislike, NULL=sem avaliação. read_at NULL = não lido pelo
-- paciente (é o que acende o badge na toolbar).
--
-- Cobre as três combinações válidas da feature — só avaliação, só comentário e
-- as duas — e deixa a interação 5 SEM feedback de propósito, para demonstrar
-- que interação sem feedback não aparece na tela do paciente.
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.AiHistoryFeedback (id, ai_history_id, nutritionist_id, rating, comment, read_at, created_at, updated_at) VALUES
  (1, 1, 1, 1,    'Boa escolha. Pode manter o brócolis como acompanhamento fixo do almoço.', NULL, NOW() - INTERVAL 3 DAY, NOW() - INTERVAL 3 DAY),
  (2, 2, 1, 2,    'Prefiro que você fique no arroz integral. A quinoa sai caro para o seu orçamento e não traz ganho relevante aqui.', NULL, NOW() - INTERVAL 2 DAY, NOW() - INTERVAL 2 DAY),
  (3, 3, 1, 1,    NULL, NULL, NOW() - INTERVAL 1 DAY, NOW() - INTERVAL 1 DAY),
  (4, 4, 1, NULL, 'A conta está certa, mas prefira a banana antes do treino pelo potássio.', NOW() - INTERVAL 2 HOUR, NOW() - INTERVAL 20 HOUR, NOW() - INTERVAL 20 HOUR);

-- ---------------------------------------------------------------------------
-- Chat entre a Dra. Ana e o João. sender: 1=paciente 2=nutricionista.
-- read_at NULL = o destinatário ainda não leu: a última do João acende o badge
-- do botão de chat no detalhe do paciente, e a última da Dra. Ana soma no
-- badge da home do João (junto com o feedback não lido acima).
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.ChatMessage (id, nutritionist_id, patient_id, sender, body, read_at, created_at, updated_at) VALUES
  (1, 1, 1, 1, 'Oi, doutora! Posso trocar o arroz do almoço por batata-doce nos dias de treino?', NOW() - INTERVAL 2 DAY, NOW() - INTERVAL 2 DAY, NOW() - INTERVAL 2 DAY),
  (2, 1, 1, 2, 'Pode sim, João. Use 150g de batata-doce no lugar das 4 colheres de arroz.', NOW() - INTERVAL 2 DAY, NOW() - INTERVAL 2 DAY + INTERVAL 30 MINUTE, NOW() - INTERVAL 2 DAY + INTERVAL 30 MINUTE),
  (3, 1, 1, 2, 'Vi que você usou a IA para trocar o lanche. Deixei um comentário lá, dá uma olhada.', NULL, NOW() - INTERVAL 19 HOUR, NOW() - INTERVAL 19 HOUR),
  (4, 1, 1, 1, 'Vi sim, obrigado! Essa semana consegui bater a meta de proteína todos os dias.', NULL, NOW() - INTERVAL 3 HOUR, NOW() - INTERVAL 3 HOUR);

-- ---------------------------------------------------------------------------
-- Consultas do João (card de resumo + histórico de consultas).
-- status: 1=Em andamento 2=Finalizada. weight em kg (int).
-- A finalizada tem ai_summary preenchido (mostra o diferencial de IA).
-- ---------------------------------------------------------------------------
INSERT INTO nutritiouz.Consultation
  (id, nutritionist_id, patient_id, status, title, notes, observations, next_steps, weight, measurements, ai_summary, consultation_date, created_at) VALUES
  (1, 1, 1, 2, 'Primeira consulta',
   'Paciente relata rotina sedentária e vontade de perder ~8kg em 4 meses.',
   'Boa adesão ao registro alimentar. Ingestão calórica abaixo da meta em alguns dias.',
   'Aumentar proteína no café da manhã; incluir 3 treinos de força por semana.',
   85, 'Cintura: 96cm',
   'Paciente iniciou acompanhamento com objetivo de perda de peso (~8kg/4 meses). Rotina sedentária. Plano: elevar proteína matinal, iniciar treino de força 3x/semana e manter o registro diário. Adesão inicial ao app boa; consumo calórico ocasionalmente abaixo da meta — monitorar para evitar déficit excessivo.',
   NOW() - INTERVAL 20 DAY, NOW() - INTERVAL 20 DAY),
  (2, 1, 1, 1, 'Retorno — 3 semanas',
   'Retorno para avaliar evolução das primeiras semanas.',
   NULL, NULL,
   83, 'Cintura: 94cm',
   NULL,
   NOW(), NOW());
