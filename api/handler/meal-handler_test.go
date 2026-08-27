package handler

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Testes do registro de alimentos em refeição. Reaproveitam o TestMain e o
// requireDB de ai-feedback-handler_test.go — o pacote é o mesmo.
//
// O que se testa aqui só o banco garante: o upsert sobre a PK composta de
// MealFood, a idempotência do find-or-create sob a UNIQUE de UserDayMeal, e o
// escopo do catálogo acessível.

// mealFixture é um usuário com um catálogo de alimentos em quatro situações
// distintas, que é o que separa listAccessibleFoods de um filtro por created_by.
type mealFixture struct {
	userID         uint
	nutritionistID uint
	mealID         uint
	day            time.Time

	// criado pelo usuário e já comido — o caso trivial.
	eatenFoodID uint
	// prescrito pelo nutricionista e nunca comido.
	prescribedFoodID uint
	// criado pelo nutricionista, comido pelo usuário, e SEM linha de prescrição:
	// é o alimento que sobra quando DeletePatientFoodHandler remove a ponte mas
	// preserva o UserFood. Um filtro por created_by não o encontraria.
	unprescribedButEatenFoodID uint
	// created_by igual ao id do usuário, porém nunca comido: simula o alimento de
	// um nutricionista cujo id colide com o do usuário. NÃO pode aparecer.
	ghostFoodID uint
}

func newMealFixture(t *testing.T) mealFixture {
	t.Helper()

	unique := time.Now().UnixNano()
	now := time.Now().UTC()

	nutritionist := schemas.Nutritionist{
		Name:      "Nutri Refeicao",
		Email:     fmt.Sprintf("nutri-meal-%d@test.local", unique),
		Password:  "x",
		Phone:     "0",
		CRN:       fmt.Sprintf("M%d", unique%1_000_000_000),
		CreatedAt: now,
	}
	if err := db.Table(tables.Nutritionist).Create(&nutritionist).Error; err != nil {
		t.Fatalf("criando nutricionista: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.Nutritionist).Where("id = ?", nutritionist.ID).Delete(&schemas.Nutritionist{})
	})

	user := schemas.User{
		Name:      "Usuario Refeicao",
		Email:     fmt.Sprintf("user-meal-%d@test.local", unique),
		Password:  "x",
		BirthDate: time.Date(1990, time.January, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt: now,
	}
	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		t.Fatalf("criando usuário: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.User).Where("id = ?", user.ID).Delete(&schemas.User{})
	})

	// UserFood não tem FK em created_by, então nada o remove por cascata: cada
	// alimento registra a própria limpeza. A ordem LIFO garante que os alimentos
	// só saem depois das refeições que os referenciam (MealFood.food_id não tem
	// ON DELETE CASCADE).
	newFood := func(name string, createdBy uint, calories int) uint {
		food := schemas.UserFood{
			Name:      fmt.Sprintf("%s %d", name, unique),
			Weight:    100,
			Calories:  calories,
			Protein:   5,
			Carbs:     20,
			Fats:      2,
			CreatedBy: createdBy,
			CreatedAt: now,
		}
		if err := db.Table(tables.UserFood).Create(&food).Error; err != nil {
			t.Fatalf("criando alimento %s: %v", name, err)
		}
		t.Cleanup(func() {
			db.Table(tables.UserFood).Where("id = ?", food.ID).Delete(&schemas.UserFood{})
		})
		return food.ID
	}

	eaten := newFood("Arroz", user.ID, 130)
	prescribed := newFood("Brocolis", nutritionist.ID, 35)
	unprescribedButEaten := newFood("Couve", nutritionist.ID, 27)
	ghost := newFood("Dieta fantasma", user.ID, 999)

	prescription := schemas.NutritionistPatientFood{
		NutritionistID: nutritionist.ID,
		PatientID:      user.ID,
		FoodID:         prescribed,
		CreatedAt:      now,
	}
	if err := db.Table(tables.NutritionistPatientFood).Create(&prescription).Error; err != nil {
		t.Fatalf("prescrevendo alimento: %v", err)
	}

	// Dia fixo no passado, longe de "hoje", para não colidir com dados de seed.
	day := time.Date(2019, time.March, 14, 0, 0, 0, 0, time.UTC)
	meal := schemas.UserDayMeal{Type: schemas.MealTypeBreakfast, UserID: user.ID, Day: day}
	if err := db.Table(tables.UserDayMeal).Create(&meal).Error; err != nil {
		t.Fatalf("criando refeição: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserDayMeal).Where("id = ?", meal.ID).Delete(&schemas.UserDayMeal{})
	})

	for _, foodID := range []uint{eaten, unprescribedButEaten} {
		link := schemas.MealFood{MealID: meal.ID, FoodID: foodID, Quantity: 1}
		if err := db.Table(tables.MealFood).Create(&link).Error; err != nil {
			t.Fatalf("vinculando alimento à refeição: %v", err)
		}
	}

	return mealFixture{
		userID:                     user.ID,
		nutritionistID:             nutritionist.ID,
		mealID:                     meal.ID,
		day:                        day,
		eatenFoodID:                eaten,
		prescribedFoodID:           prescribed,
		unprescribedButEatenFoodID: unprescribedButEaten,
		ghostFoodID:                ghost,
	}
}

func (f mealFixture) countMealFood(t *testing.T, mealID, foodID uint) int64 {
	t.Helper()
	var n int64
	if err := db.Table(tables.MealFood).
		Where("meal_id = ? AND food_id = ?", mealID, foodID).
		Count(&n).Error; err != nil {
		t.Fatalf("contando meal_food: %v", err)
	}
	return n
}

func (f mealFixture) quantityOf(t *testing.T, mealID, foodID uint) int {
	t.Helper()
	var row schemas.MealFood
	if err := db.Table(tables.MealFood).
		Where("meal_id = ? AND food_id = ?", mealID, foodID).
		First(&row).Error; err != nil {
		t.Fatalf("lendo meal_food: %v", err)
	}
	return row.Quantity
}

func TestFindOrCreateUserDayMealIsIdempotent(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	// Um tipo de refeição que a fixture não criou, para exercitar o ramo de
	// criação e, na segunda chamada, o de busca.
	day := f.day.AddDate(0, 0, 1)

	first, err := findOrCreateUserDayMeal(f.userID, day, schemas.MealTypeDinner)
	if err != nil {
		t.Fatalf("primeira chamada: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserDayMeal).Where("id = ?", first.ID).Delete(&schemas.UserDayMeal{})
	})

	second, err := findOrCreateUserDayMeal(f.userID, day, schemas.MealTypeDinner)
	if err != nil {
		t.Fatalf("segunda chamada: %v", err)
	}

	if first.ID == 0 {
		t.Fatal("refeição criada sem id")
	}
	if first.ID != second.ID {
		t.Fatalf("esperava o mesmo id, veio %d e %d", first.ID, second.ID)
	}
}

func TestListAccessibleFoodsScopesByUsageNotCreatedBy(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	foods, err := listAccessibleFoods(f.userID)
	if err != nil {
		t.Fatalf("listAccessibleFoods: %v", err)
	}

	byID := make(map[uint]schemas.FoodDTO, len(foods))
	for _, food := range foods {
		byID[food.ID] = food
	}

	if _, ok := byID[f.eatenFoodID]; !ok {
		t.Error("alimento comido pelo usuário deveria aparecer")
	}
	if _, ok := byID[f.prescribedFoodID]; !ok {
		t.Error("alimento prescrito deveria aparecer")
	}
	// A regressão que o escopo por uso evita.
	if _, ok := byID[f.unprescribedButEatenFoodID]; !ok {
		t.Error("alimento criado pelo nutricionista, comido e sem prescrição deveria aparecer")
	}
	// O vazamento que o escopo por uso evita.
	if _, ok := byID[f.ghostFoodID]; ok {
		t.Error("alimento nunca comido não deveria aparecer só por created_by coincidir")
	}

	if !byID[f.prescribedFoodID].ByNutritionist {
		t.Error("alimento prescrito deveria vir com byNutritionist true")
	}
	if byID[f.eatenFoodID].ByNutritionist {
		t.Error("alimento do próprio usuário não deveria vir com byNutritionist true")
	}
	// Chegou pela query de uso, mas não está prescrito: o carimbo vem do
	// conjunto de prescritos, não da query de origem.
	if byID[f.unprescribedButEatenFoodID].ByNutritionist {
		t.Error("alimento sem prescrição não deveria vir com byNutritionist true")
	}
}

// Prova do clause.OnConflict: gravar a MESMA quantidade duas vezes é o caso
// dominante do lote (toda linha pré-marcada que o usuário não tocou) e não pode
// falhar nem duplicar linha.
func TestSaveMealFoodsBatchIsIdempotent(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	request := AddFoodsToMealRequest{
		MealType: schemas.MealTypeLunch,
		Day:      f.day.Format("2006-01-02"),
		Foods: []BatchFoodItem{
			{ID: f.eatenFoodID, Quantity: 2},
			{ID: f.prescribedFoodID, Quantity: 3},
		},
	}

	first, err := saveMealFoodsBatch(f.userID, request)
	if err != nil {
		t.Fatalf("primeiro lote: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserDayMeal).Where("id = ?", first.MealId).Delete(&schemas.UserDayMeal{})
	})

	if first.Day != request.Day {
		t.Errorf("day devia voltar como %q, veio %q", request.Day, first.Day)
	}
	if len(first.Foods) != 2 {
		t.Fatalf("esperava 2 alimentos na resposta, veio %d", len(first.Foods))
	}

	second, err := saveMealFoodsBatch(f.userID, request)
	if err != nil {
		t.Fatalf("segundo lote com quantidades idênticas: %v", err)
	}
	if second.MealId != first.MealId {
		t.Errorf("esperava a mesma refeição, veio %d e %d", first.MealId, second.MealId)
	}

	for _, foodID := range []uint{f.eatenFoodID, f.prescribedFoodID} {
		if n := f.countMealFood(t, first.MealId, foodID); n != 1 {
			t.Errorf("alimento %d: esperava 1 linha em MealFood, veio %d", foodID, n)
		}
	}
}

func TestSaveMealFoodsBatchReplacesQuantity(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	base := AddFoodsToMealRequest{
		MealType: schemas.MealTypeSnack,
		Day:      f.day.Format("2006-01-02"),
		Foods:    []BatchFoodItem{{ID: f.eatenFoodID, Quantity: 2}},
	}

	first, err := saveMealFoodsBatch(f.userID, base)
	if err != nil {
		t.Fatalf("primeiro lote: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserDayMeal).Where("id = ?", first.MealId).Delete(&schemas.UserDayMeal{})
	})

	base.Foods = []BatchFoodItem{{ID: f.eatenFoodID, Quantity: 7}}
	if _, err := saveMealFoodsBatch(f.userID, base); err != nil {
		t.Fatalf("segundo lote: %v", err)
	}

	if q := f.quantityOf(t, first.MealId, f.eatenFoodID); q != 7 {
		t.Errorf("esperava quantidade 7, veio %d", q)
	}
	if n := f.countMealFood(t, first.MealId, f.eatenFoodID); n != 1 {
		t.Errorf("esperava 1 linha em MealFood, veio %d", n)
	}
}

func TestSaveMealFoodsBatchRejectsInaccessibleFood(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	request := AddFoodsToMealRequest{
		MealType: schemas.MealTypeDinner,
		Day:      f.day.Format("2006-01-02"),
		Foods: []BatchFoodItem{
			{ID: f.eatenFoodID, Quantity: 1},
			// Nunca comido nem prescrito: fora do catálogo acessível.
			{ID: f.ghostFoodID, Quantity: 1},
		},
	}

	if _, err := saveMealFoodsBatch(f.userID, request); !errors.Is(err, errBatchFoodNotFound) {
		t.Fatalf("esperava errBatchFoodNotFound, veio %v", err)
	}

	// Tudo-ou-nada: nem o item válido pode ter sido gravado, e a refeição do tipo
	// Dinner não deve nem ter sido criada.
	var mealCount int64
	if err := db.Table(tables.UserDayMeal).
		Where("user_id = ? AND day = ? AND type = ?", f.userID, f.day.Format("2006-01-02"), schemas.MealTypeDinner).
		Count(&mealCount).Error; err != nil {
		t.Fatalf("contando refeições: %v", err)
	}
	if mealCount != 0 {
		t.Errorf("lote reprovado não devia ter criado refeição, veio %d", mealCount)
	}
}

func TestSaveMealFoodsBatchValidation(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	day := f.day.Format("2006-01-02")
	valid := []BatchFoodItem{{ID: f.eatenFoodID, Quantity: 1}}

	cases := []struct {
		name    string
		request AddFoodsToMealRequest
		want    error
	}{
		{"tipo de refeicao invalido", AddFoodsToMealRequest{MealType: 9, Day: day, Foods: valid}, errBatchInvalidMealType},
		{"lote vazio", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day}, errBatchNoFoods},
		{"quantidade zero", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: []BatchFoodItem{{ID: f.eatenFoodID, Quantity: 0}}}, errBatchInvalidQuantity},
		{"quantidade acima do teto", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: []BatchFoodItem{{ID: f.eatenFoodID, Quantity: maxFoodQuantity + 1}}}, errBatchInvalidQuantity},
		{"id zero", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: []BatchFoodItem{{ID: 0, Quantity: 1}}}, errBatchInvalidFoodID},
		{"id repetido", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: []BatchFoodItem{{ID: f.eatenFoodID, Quantity: 1}, {ID: f.eatenFoodID, Quantity: 2}}}, errBatchInvalidFoodID},
		{"data malformada", AddFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: "14/03/2019", Foods: valid}, errBatchInvalidDay},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := saveMealFoodsBatch(f.userID, tc.request); !errors.Is(err, tc.want) {
				t.Fatalf("esperava %v, veio %v", tc.want, err)
			}
		})
	}
}

func TestSaveMealFoodsBatchRejectsTooManyFoods(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	foods := make([]BatchFoodItem, 0, maxBatchFoods+1)
	for i := 0; i <= maxBatchFoods; i++ {
		foods = append(foods, BatchFoodItem{ID: uint(i + 1), Quantity: 1})
	}

	request := AddFoodsToMealRequest{
		MealType: schemas.MealTypeLunch,
		Day:      f.day.Format("2006-01-02"),
		Foods:    foods,
	}

	if _, err := saveMealFoodsBatch(f.userID, request); !errors.Is(err, errBatchTooManyFoods) {
		t.Fatalf("esperava errBatchTooManyFoods, veio %v", err)
	}
}
