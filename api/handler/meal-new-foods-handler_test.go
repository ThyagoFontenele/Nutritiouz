package handler

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Registro de alimentos novos em lote (usado pelo registro por foto). Reusa o
// newMealFixture de meal-handler_test.go.

// cleanupFoods apaga, ao fim do teste, os alimentos que o lote criou. Como é
// registrado depois do fixture, roda antes da limpeza dele — então precisa
// soltar os vínculos MealFood primeiro (food_id não tem cascade). Ids do
// próprio fixture são ignorados: ele mesmo os limpa.
func cleanupFoods(t *testing.T, f mealFixture, foods []schemas.FoodDTO) {
	t.Helper()
	fixtureIDs := map[uint]bool{f.eatenFoodID: true, f.prescribedFoodID: true,
		f.unprescribedButEatenFoodID: true, f.ghostFoodID: true}

	ids := make([]uint, 0, len(foods))
	for _, food := range foods {
		if !fixtureIDs[food.ID] {
			ids = append(ids, food.ID)
		}
	}
	if len(ids) == 0 {
		return
	}

	t.Cleanup(func() {
		db.Table(tables.MealFood).Where("food_id IN ?", ids).Delete(&schemas.MealFood{})
		db.Table(tables.UserFood).Where("id IN ?", ids).Delete(&schemas.UserFood{})
	})
}

func TestSaveNewMealFoodsCreatesAndLinks(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	unique := time.Now().UnixNano()
	request := AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{
			{Name: fmt.Sprintf("Arroz foto %d", unique), Weight: 150, Calories: 190, Protein: 4, Carbs: 42, Fats: 0, Quantity: 1},
			{Name: fmt.Sprintf("Feijao foto %d", unique), Weight: 100, Calories: 76, Protein: 5, Carbs: 14, Fats: 1, Quantity: 2},
		},
	}

	response, err := saveNewMealFoods(f.userID, request)
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)
	if response.MealId != f.mealID {
		t.Fatalf("mealId = %d, esperava a refeição existente %d", response.MealId, f.mealID)
	}
	if len(response.Foods) != 2 {
		t.Fatalf("esperava 2 alimentos, veio %d", len(response.Foods))
	}
	for i, food := range response.Foods {
		if food.ID == 0 {
			t.Fatalf("alimento %d sem id", i)
		}
		if got := f.quantityOf(t, f.mealID, food.ID); got != request.Foods[i].Quantity {
			t.Fatalf("quantidade de %s = %d, esperava %d", food.Name, got, request.Foods[i].Quantity)
		}
	}
}

func TestSaveNewMealFoodsReusesIdenticalFoodAndSumsQuantity(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	item := NewBatchFoodItem{
		Name: fmt.Sprintf("Frango foto %d", time.Now().UnixNano()), Weight: 120,
		Calories: 190, Protein: 36, Carbs: 0, Fats: 4, Quantity: 1,
	}
	request := AddNewFoodsToMealRequest{MealType: schemas.MealTypeBreakfast, Day: f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{item}}

	first, err := saveNewMealFoods(f.userID, request)
	if err != nil {
		t.Fatalf("primeiro registro: %v", err)
	}
	cleanupFoods(t, f, first.Foods)

	// Mesmo alimento de novo, com o nome em outra caixa e repetido no pedido.
	again := item
	again.Name = strings.ToUpper(item.Name)
	request.Foods = []NewBatchFoodItem{again, item}
	second, err := saveNewMealFoods(f.userID, request)
	if err != nil {
		t.Fatalf("segundo registro: %v", err)
	}
	cleanupFoods(t, f, second.Foods)

	if len(second.Foods) != 1 || second.Foods[0].ID != first.Foods[0].ID {
		t.Fatalf("esperava reaproveitar o alimento %d, veio %+v", first.Foods[0].ID, second.Foods)
	}
	if got := f.quantityOf(t, f.mealID, first.Foods[0].ID); got != 3 {
		t.Fatalf("quantidade = %d, esperava 3 (1 + 2)", got)
	}
	if second.Foods[0].Quantity != 3 {
		t.Fatalf("resposta com quantidade %d, esperava 3", second.Foods[0].Quantity)
	}
}

func TestSaveNewMealFoodsDoesNotReuseOtherUsersFood(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	// O "fantasma" tem created_by igual ao usuário, mas ele nunca o comeu.
	var ghost schemas.UserFood
	if err := db.Table(tables.UserFood).First(&ghost, f.ghostFoodID).Error; err != nil {
		t.Fatalf("lendo alimento fantasma: %v", err)
	}

	response, err := saveNewMealFoods(f.userID, AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{{Name: ghost.Name, Weight: ghost.Weight, Calories: ghost.Calories,
			Protein: ghost.Protein, Carbs: ghost.Carbs, Fats: ghost.Fats, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)
	if response.Foods[0].ID == f.ghostFoodID {
		t.Fatal("reaproveitou um alimento que o usuário nunca registrou")
	}
}

func TestSaveNewMealFoodsValidation(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	day := f.day.Format("2006-01-02")
	valid := NewBatchFoodItem{Name: "Arroz", Weight: 100, Calories: 130, Protein: 3, Carbs: 28, Fats: 0, Quantity: 1}
	with := func(change func(*NewBatchFoodItem)) []NewBatchFoodItem {
		item := valid
		change(&item)
		return []NewBatchFoodItem{item}
	}

	cases := []struct {
		name    string
		request AddNewFoodsToMealRequest
		want    error
	}{
		{"tipo de refeicao invalido", AddNewFoodsToMealRequest{MealType: 0, Day: day, Foods: []NewBatchFoodItem{valid}}, errBatchInvalidMealType},
		{"lote vazio", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day}, errBatchNoFoods},
		{"nome curto", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: with(func(i *NewBatchFoodItem) { i.Name = " ab " })}, errBatchInvalidFood},
		{"peso zero", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: with(func(i *NewBatchFoodItem) { i.Weight = 0 })}, errBatchInvalidFood},
		{"macro negativo", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: with(func(i *NewBatchFoodItem) { i.Fats = -1 })}, errBatchInvalidFood},
		{"quantidade zero", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: day,
			Foods: with(func(i *NewBatchFoodItem) { i.Quantity = 0 })}, errBatchInvalidQuantity},
		{"data malformada", AddNewFoodsToMealRequest{MealType: schemas.MealTypeLunch, Day: "14/03/2019",
			Foods: []NewBatchFoodItem{valid}}, errBatchInvalidDay},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := saveNewMealFoods(f.userID, tc.request); !errors.Is(err, tc.want) {
				t.Fatalf("esperava %v, veio %v", tc.want, err)
			}
		})
	}
}

// A IA estima macros um pouco diferentes a cada foto; mesmo nome e peso já
// bastam para reaproveitar, e ficam os macros da porção existente.
func TestSaveNewMealFoodsReusesSamePortionWithDifferentMacros(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	var eaten schemas.UserFood
	if err := db.Table(tables.UserFood).First(&eaten, f.eatenFoodID).Error; err != nil {
		t.Fatalf("lendo alimento da fixture: %v", err)
	}

	response, err := saveNewMealFoods(f.userID, AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeLunch,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{{Name: " " + strings.ToLower(eaten.Name), Weight: eaten.Weight,
			Calories: eaten.Calories + 3, Protein: eaten.Protein + 1, Carbs: eaten.Carbs, Fats: eaten.Fats, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)
	t.Cleanup(func() {
		db.Table(tables.MealFood).Where("meal_id = ?", response.MealId).Delete(&schemas.MealFood{})
		db.Table(tables.UserDayMeal).Where("id = ?", response.MealId).Delete(&schemas.UserDayMeal{})
	})

	if len(response.Foods) != 1 || response.Foods[0].ID != f.eatenFoodID {
		t.Fatalf("esperava reaproveitar o alimento %d, veio %+v", f.eatenFoodID, response.Foods)
	}
	if response.Foods[0].Calories != eaten.Calories {
		t.Fatalf("calorias = %d, esperava as da porção existente (%d)", response.Foods[0].Calories, eaten.Calories)
	}
}

// Uma porção prescrita pelo nutricionista, nunca comida, também é reaproveitada.
func TestSaveNewMealFoodsReusesPrescribedPortion(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	var prescribed schemas.UserFood
	if err := db.Table(tables.UserFood).First(&prescribed, f.prescribedFoodID).Error; err != nil {
		t.Fatalf("lendo alimento prescrito: %v", err)
	}

	response, err := saveNewMealFoods(f.userID, AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{{Name: prescribed.Name, Weight: prescribed.Weight,
			Calories: prescribed.Calories + 5, Protein: 1, Carbs: 1, Fats: 1, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)
	t.Cleanup(func() {
		db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", f.mealID, f.prescribedFoodID).Delete(&schemas.MealFood{})
	})

	if len(response.Foods) != 1 || response.Foods[0].ID != f.prescribedFoodID {
		t.Fatalf("esperava reaproveitar o prescrito %d, veio %+v", f.prescribedFoodID, response.Foods)
	}
}

// Dois itens iguais de um alimento que ainda não existia viram um só.
func TestSaveNewMealFoodsMergesNewDuplicatesInSameRequest(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	name := fmt.Sprintf("Feijao foto %d", time.Now().UnixNano())
	response, err := saveNewMealFoods(f.userID, AddNewFoodsToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Day:      f.day.Format("2006-01-02"),
		Foods: []NewBatchFoodItem{
			{Name: name, Weight: 100, Calories: 76, Protein: 5, Carbs: 14, Fats: 1, Quantity: 1},
			{Name: strings.ToUpper(name), Weight: 100, Calories: 80, Protein: 5, Carbs: 14, Fats: 1, Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("saveNewMealFoods: %v", err)
	}
	cleanupFoods(t, f, response.Foods)

	if len(response.Foods) != 1 || response.Foods[0].Quantity != 3 {
		t.Fatalf("esperava um alimento com quantidade 3, veio %+v", response.Foods)
	}
	var n int64
	db.Table(tables.UserFood).Where("LOWER(name) = LOWER(?)", name).Count(&n)
	if n != 1 {
		t.Fatalf("esperava 1 alimento criado, há %d", n)
	}
}
