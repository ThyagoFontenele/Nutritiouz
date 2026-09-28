package handler

import (
	"errors"
	"testing"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Registro de um alimento pelo formulário (saveMealFood). Reusa o
// newMealFixture de meal-handler_test.go: o alimento "eaten" está só no café
// da manhã de f.day; o "prescribed" nunca foi comido.

func loadFood(t *testing.T, id uint) schemas.UserFood {
	t.Helper()
	var food schemas.UserFood
	if err := db.Table(tables.UserFood).First(&food, id).Error; err != nil {
		t.Fatalf("lendo alimento %d: %v", id, err)
	}
	return food
}

func foodDTO(food schemas.UserFood, weight, calories int) schemas.FoodDTO {
	dto := food.ToResponse(1)
	dto.Weight = weight
	dto.Calories = calories
	return dto
}

// cleanupSavedFood desfaz o que saveMealFood criou: o almoço de f.day, se
// existir, e o alimento novo, quando não é um da fixture.
func cleanupSavedFood(t *testing.T, f mealFixture, foodID uint) {
	t.Helper()
	fixtureIDs := map[uint]bool{f.eatenFoodID: true, f.prescribedFoodID: true,
		f.unprescribedButEatenFoodID: true, f.ghostFoodID: true}

	t.Cleanup(func() {
		var meals []schemas.UserDayMeal
		db.Table(tables.UserDayMeal).Where("user_id = ? AND id <> ?", f.userID, f.mealID).Find(&meals)
		for _, meal := range meals {
			db.Table(tables.MealFood).Where("meal_id = ?", meal.ID).Delete(&schemas.MealFood{})
			db.Table(tables.UserDayMeal).Where("id = ?", meal.ID).Delete(&schemas.UserDayMeal{})
		}
		if !fixtureIDs[foodID] {
			db.Table(tables.MealFood).Where("food_id = ?", foodID).Delete(&schemas.MealFood{})
			db.Table(tables.UserFood).Where("id = ?", foodID).Delete(&schemas.UserFood{})
		}
	})
}

// A regressão principal: escolher um alimento no autocomplete, mudar o peso e
// registrar em outra refeição não pode alterar o alimento da refeição antiga.
func TestSaveMealFoodNewPortionDoesNotRewriteOtherMeals(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	original := loadFood(t, f.eatenFoodID)

	response, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{
		MealType: schemas.MealTypeLunch,
		Food:     foodDTO(original, 150, 195),
	})
	if err != nil {
		t.Fatalf("saveMealFood: %v", err)
	}
	cleanupSavedFood(t, f, response.Food.ID)

	if response.Food.ID == f.eatenFoodID {
		t.Fatal("a nova porção deveria ser outro alimento")
	}
	if response.Food.Weight != 150 || response.Food.Calories != 195 {
		t.Fatalf("porção salva inesperada: %+v", response.Food)
	}
	if response.ReplacedFoodID != 0 {
		t.Fatalf("nada deveria ter sido substituído, veio %d", response.ReplacedFoodID)
	}

	if after := loadFood(t, f.eatenFoodID); after.Weight != original.Weight || after.Calories != original.Calories {
		t.Fatalf("o alimento original foi alterado: %+v", after)
	}
	if f.countMealFood(t, f.mealID, f.eatenFoodID) != 1 {
		t.Fatal("o café da manhã deveria continuar com o alimento original")
	}
	if f.countMealFood(t, response.MealId, response.Food.ID) != 1 {
		t.Fatal("a nova porção deveria estar vinculada ao almoço")
	}
}

// Uma porção com o mesmo nome e peso de uma que o usuário já tem (e que a busca
// agrupada não mostra) é reaproveitada, sem 409 e sem duplicar.
func TestSaveMealFoodReusesExistingPortion(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	original := loadFood(t, f.eatenFoodID)

	dto := foodDTO(original, original.Weight, original.Calories+7)
	dto.ID = 0
	dto.Name = "  " + original.Name + " "

	response, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{MealType: schemas.MealTypeLunch, Food: dto})
	if err != nil {
		t.Fatalf("saveMealFood: %v", err)
	}
	cleanupSavedFood(t, f, response.Food.ID)

	if response.Food.ID != f.eatenFoodID {
		t.Fatalf("esperava reaproveitar o alimento %d, veio %d", f.eatenFoodID, response.Food.ID)
	}
	// Os macros gravados são os da porção existente, e a resposta diz isso.
	if response.Food.Calories != original.Calories {
		t.Fatalf("calorias = %d, esperava as da porção existente (%d)", response.Food.Calories, original.Calories)
	}
}

// Editar um item que só existe nesta refeição altera o próprio alimento.
func TestSaveMealFoodEditsInPlaceWhenOnlyUsedInThisMeal(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	original := loadFood(t, f.eatenFoodID)

	dto := foodDTO(original, 80, 104)
	dto.Quantity = 2
	response, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{MealType: schemas.MealTypeBreakfast, Food: dto})
	if err != nil {
		t.Fatalf("saveMealFood: %v", err)
	}

	if response.Food.ID != f.eatenFoodID || response.ReplacedFoodID != 0 {
		t.Fatalf("esperava editar o próprio alimento, veio id %d (substituído %d)", response.Food.ID, response.ReplacedFoodID)
	}
	if after := loadFood(t, f.eatenFoodID); after.Weight != 80 || after.Calories != 104 {
		t.Fatalf("alimento não foi atualizado: %+v", after)
	}
	// Antes a quantidade da edição com mudança de peso era ignorada.
	if q := f.quantityOf(t, f.mealID, f.eatenFoodID); q != 2 {
		t.Fatalf("quantidade = %d, esperava 2", q)
	}
}

// Editar um item que também aparece em outra refeição cria uma nova porção,
// que toma o lugar dele nesta refeição; a outra fica intacta.
func TestSaveMealFoodEditUsedElsewhereReplacesItemInThisMeal(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	original := loadFood(t, f.eatenFoodID)

	lunch, err := findOrCreateUserDayMeal(f.userID, f.day, schemas.MealTypeLunch)
	if err != nil {
		t.Fatalf("criando almoço: %v", err)
	}
	if err := db.Table(tables.MealFood).Create(&schemas.MealFood{MealID: lunch.ID, FoodID: f.eatenFoodID, Quantity: 1}).Error; err != nil {
		t.Fatalf("vinculando ao almoço: %v", err)
	}

	response, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Food:     foodDTO(original, 200, 260),
	})
	if err != nil {
		t.Fatalf("saveMealFood: %v", err)
	}
	cleanupSavedFood(t, f, response.Food.ID)

	if response.Food.ID == f.eatenFoodID || response.ReplacedFoodID != f.eatenFoodID {
		t.Fatalf("esperava nova porção substituindo %d, veio id %d (substituído %d)",
			f.eatenFoodID, response.Food.ID, response.ReplacedFoodID)
	}
	if f.countMealFood(t, f.mealID, f.eatenFoodID) != 0 {
		t.Fatal("o item original deveria ter saído do café da manhã")
	}
	if f.countMealFood(t, lunch.ID, f.eatenFoodID) != 1 {
		t.Fatal("o almoço deveria continuar com o alimento original")
	}
	if after := loadFood(t, f.eatenFoodID); after.Weight != original.Weight {
		t.Fatalf("o alimento original foi alterado: %+v", after)
	}
}

// O paciente ajustar a porção de um alimento prescrito não altera a prescrição.
func TestSaveMealFoodDoesNotRewritePrescribedFood(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	prescribed := loadFood(t, f.prescribedFoodID)

	response, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Food:     foodDTO(prescribed, 250, 88),
	})
	if err != nil {
		t.Fatalf("saveMealFood: %v", err)
	}
	cleanupSavedFood(t, f, response.Food.ID)

	if response.Food.ID == f.prescribedFoodID {
		t.Fatal("a porção ajustada deveria ser outro alimento")
	}
	if after := loadFood(t, f.prescribedFoodID); after.Weight != prescribed.Weight || after.Calories != prescribed.Calories {
		t.Fatalf("o alimento prescrito foi alterado: %+v", after)
	}
}

func TestSaveMealFoodRejectsInaccessibleFood(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)
	ghost := loadFood(t, f.ghostFoodID)

	_, err := saveMealFood(f.userID, f.day, AddFoodToMealRequest{
		MealType: schemas.MealTypeBreakfast,
		Food:     foodDTO(ghost, ghost.Weight, ghost.Calories),
	})
	if !errors.Is(err, errMealFoodNotFound) {
		t.Fatalf("err = %v, esperava errMealFoodNotFound", err)
	}
}
