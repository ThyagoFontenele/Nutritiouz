package handler

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Testes das substituições de alimentos. A validação dos ids é pura; os demais
// reaproveitam o TestMain, o requireDB e o newFixture de
// ai-feedback-handler_test.go.

func TestSanitizeSubstituteIDsDeduplicates(t *testing.T) {
	got, err := sanitizeSubstituteIDs(1, []uint{3, 2, 3})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if want := []uint{3, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("ids = %v, esperado %v", got, want)
	}
}

func TestSanitizeSubstituteIDsRejectsInvalid(t *testing.T) {
	tooMany := make([]uint, maxFoodSubstitutes+1)
	for i := range tooMany {
		tooMany[i] = uint(i + 2)
	}

	for name, tc := range map[string]struct {
		ids  []uint
		want error
	}{
		"vazio":           {nil, errSubstituteNoFoods},
		"zero":            {[]uint{2, 0}, errSubstituteInvalidFood},
		"o próprio":       {[]uint{2, 1}, errSubstituteSelf},
		"acima do limite": {tooMany, errSubstituteTooManyFoods},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := sanitizeSubstituteIDs(1, tc.ids); !errors.Is(err, tc.want) {
				t.Errorf("erro = %v, esperado %v", err, tc.want)
			}
		})
	}
}

// prescribeFood cria um alimento e o prescreve ao paciente do fixture. O
// alimento registra a própria limpeza; a prescrição e as substituições saem com
// ele por ON DELETE CASCADE.
func prescribeFood(t *testing.T, f fixture, name string) uint {
	t.Helper()

	food := schemas.UserFood{
		Name:      fmt.Sprintf("%s %d", name, time.Now().UnixNano()),
		Weight:    100,
		Calories:  200,
		Protein:   20,
		Carbs:     5,
		Fats:      10,
		CreatedBy: f.nutritionistID,
		CreatedAt: time.Now().UTC(),
	}
	if err := db.Table(tables.UserFood).Create(&food).Error; err != nil {
		t.Fatalf("criando alimento %s: %v", name, err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserFood).Where("id = ?", food.ID).Delete(&schemas.UserFood{})
	})

	prescribeExistingFood(t, f, food.ID)
	return food.ID
}

// prescribeExistingFood prescreve ao paciente do fixture um alimento que já
// existe — o mesmo UserFood aparecendo para dois pacientes.
func prescribeExistingFood(t *testing.T, f fixture, foodID uint) {
	t.Helper()

	prescription := schemas.NutritionistPatientFood{
		NutritionistID: f.nutritionistID,
		PatientID:      f.patientID,
		FoodID:         foodID,
		CreatedAt:      time.Now().UTC(),
	}
	if err := db.Table(tables.NutritionistPatientFood).Create(&prescription).Error; err != nil {
		t.Fatalf("prescrevendo alimento: %v", err)
	}
}

// newSubstitutionMeal cria uma refeição do paciente com os alimentos e as
// quantidades dadas. Criada depois dos alimentos, a limpeza dela roda antes da
// deles (LIFO) e leva o MealFood junto, que não tem ON DELETE CASCADE em food_id.
func newSubstitutionMeal(t *testing.T, userID uint, quantities map[uint]int) uint {
	t.Helper()

	day := time.Date(2019, time.March, 15, 0, 0, 0, 0, time.UTC)
	meal := schemas.UserDayMeal{Type: schemas.MealTypeLunch, UserID: userID, Day: day}
	if err := db.Table(tables.UserDayMeal).Create(&meal).Error; err != nil {
		t.Fatalf("criando refeição: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserDayMeal).Where("id = ?", meal.ID).Delete(&schemas.UserDayMeal{})
	})

	for foodID, quantity := range quantities {
		link := schemas.MealFood{MealID: meal.ID, FoodID: foodID, Quantity: quantity}
		if err := db.Table(tables.MealFood).Create(&link).Error; err != nil {
			t.Fatalf("pondo alimento na refeição: %v", err)
		}
	}
	return meal.ID
}

func mealQuantities(t *testing.T, mealID uint) map[uint]int {
	t.Helper()

	var rows []schemas.MealFood
	if err := db.Table(tables.MealFood).Where("meal_id = ?", mealID).Find(&rows).Error; err != nil {
		t.Fatalf("lendo refeição: %v", err)
	}
	quantities := make(map[uint]int, len(rows))
	for _, row := range rows {
		quantities[row.FoodID] = row.Quantity
	}
	return quantities
}

func substituteIDsByFood(t *testing.T, patientID uint, foodIDs ...uint) map[uint][]uint {
	t.Helper()

	byFood, err := loadSubstituteIDs(patientID, foodIDs)
	if err != nil {
		t.Fatalf("lendo substituições: %v", err)
	}
	return byFood
}

func TestAddFoodSubstitutesIsBidirectional(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	chicken := prescribeFood(t, f, "Frango")

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish, chicken}); err != nil {
		t.Fatalf("ligando substituições: %v", err)
	}
	// Reenviar uma ligação que já existe não dá erro nem duplica.
	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, fish, []uint{meat}); err != nil {
		t.Fatalf("religando substituição: %v", err)
	}

	got := substituteIDsByFood(t, f.patientID, meat, fish, chicken)
	want := map[uint][]uint{
		meat:    {fish, chicken},
		fish:    {meat},
		chicken: {meat},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("substituições = %v, esperado %v", got, want)
	}
}

func TestAddFoodSubstitutesRequiresPrescribedFoods(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	other := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	foreign := prescribeFood(t, other, "Peixe de outro paciente")

	err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{foreign})
	if !errors.Is(err, errSubstituteNotPrescribed) {
		t.Fatalf("erro = %v, esperado %v", err, errSubstituteNotPrescribed)
	}

	if got := substituteIDsByFood(t, f.patientID, meat, foreign); len(got) != 0 {
		t.Errorf("nada deveria ser gravado, veio %v", got)
	}
}

func TestFoodSubstitutesArePerPatient(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	other := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	// Os mesmos alimentos também aparecem para o outro paciente.
	prescribeExistingFood(t, other, meat)
	prescribeExistingFood(t, other, fish)

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish}); err != nil {
		t.Fatalf("ligando substituição: %v", err)
	}

	if got := substituteIDsByFood(t, other.patientID, meat, fish); len(got) != 0 {
		t.Errorf("a ligação não deveria valer para outro paciente, veio %v", got)
	}

	otherView, err := loadFoodSubstitutes(other.patientID)
	if err != nil {
		t.Fatalf("lendo substituições do outro paciente: %v", err)
	}
	if otherView == nil || len(otherView) != 0 {
		t.Errorf("esperava [] para o outro paciente, veio %#v", otherView)
	}
}

func TestRemoveFoodSubstituteRemovesBothDirections(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	chicken := prescribeFood(t, f, "Frango")

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish, chicken}); err != nil {
		t.Fatalf("ligando substituições: %v", err)
	}

	// Remover pelo lado do peixe desfaz também carne -> peixe.
	if err := removeFoodSubstitute(f.patientID, fish, meat); err != nil {
		t.Fatalf("removendo substituição: %v", err)
	}

	got := substituteIDsByFood(t, f.patientID, meat, fish, chicken)
	want := map[uint][]uint{
		meat:    {chicken},
		chicken: {meat},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("substituições = %v, esperado %v", got, want)
	}
}

func TestDeleteFoodSubstitutionsClearsOnlyThatFood(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	chicken := prescribeFood(t, f, "Frango")

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish, chicken}); err != nil {
		t.Fatalf("ligando substituições: %v", err)
	}

	if err := deleteFoodSubstitutions(db, f.patientID, fish); err != nil {
		t.Fatalf("apagando substituições do peixe: %v", err)
	}

	got := substituteIDsByFood(t, f.patientID, meat, fish, chicken)
	want := map[uint][]uint{
		meat:    {chicken},
		chicken: {meat},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("substituições = %v, esperado %v", got, want)
	}
}

func TestUnlinkPatientDeletesFoodSubstitutions(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish}); err != nil {
		t.Fatalf("ligando substituição: %v", err)
	}

	if err := unlinkPatient(f.nutritionistID, f.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}

	if got := substituteIDsByFood(t, f.patientID, meat, fish); len(got) != 0 {
		t.Errorf("substituições deveriam sair com o desvínculo, veio %v", got)
	}
}

func TestLoadFoodSubstitutesSkipsUnprescribedFoods(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	chicken := prescribeFood(t, f, "Frango")

	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish, chicken}); err != nil {
		t.Fatalf("ligando substituições: %v", err)
	}

	// Só a ponte sai, sem passar por deleteFoodSubstitutions: é a corrida em que
	// a prescrição some enquanto a ligação é criada.
	if err := db.Table(tables.NutritionistPatientFood).
		Where("patient_id = ? AND food_id = ?", f.patientID, chicken).
		Delete(&schemas.NutritionistPatientFood{}).Error; err != nil {
		t.Fatalf("tirando a prescrição do frango: %v", err)
	}

	got, err := loadFoodSubstitutes(f.patientID)
	if err != nil {
		t.Fatalf("lendo substituições: %v", err)
	}

	if len(got) != 2 || got[0].FoodID != meat || got[1].FoodID != fish {
		t.Fatalf("esperava carne e peixe, veio %+v", got)
	}
	if subs := got[0].Substitutes; len(subs) != 1 || subs[0].ID != fish || !subs[0].ByNutritionist || subs[0].Quantity != 1 {
		t.Errorf("substitutos da carne = %+v, esperado só o peixe", subs)
	}
	if subs := got[1].Substitutes; len(subs) != 1 || subs[0].ID != meat {
		t.Errorf("substitutos do peixe = %+v, esperado só a carne", subs)
	}
}

func TestSubstituteMealFoodKeepsQuantity(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish}); err != nil {
		t.Fatalf("ligando substituição: %v", err)
	}
	mealID := newSubstitutionMeal(t, f.patientID, map[uint]int{meat: 2})

	response, err := substituteMealFood(f.patientID, SubstituteMealFoodRequest{MealID: mealID, FoodID: meat, SubstituteID: fish})
	if err != nil {
		t.Fatalf("substituindo: %v", err)
	}

	if response.MealID != mealID || response.ReplacedFoodID != meat || response.Food.ID != fish || response.Food.Quantity != 2 {
		t.Errorf("resposta = %+v, esperado o peixe com 2 porções no lugar da carne", response)
	}
	if got, want := mealQuantities(t, mealID), map[uint]int{fish: 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("refeição = %v, esperado %v", got, want)
	}
}

func TestSubstituteMealFoodMergesWithSubstituteAlreadyInMeal(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish}); err != nil {
		t.Fatalf("ligando substituição: %v", err)
	}
	mealID := newSubstitutionMeal(t, f.patientID, map[uint]int{meat: 2, fish: 1})

	response, err := substituteMealFood(f.patientID, SubstituteMealFoodRequest{MealID: mealID, FoodID: meat, SubstituteID: fish})
	if err != nil {
		t.Fatalf("substituindo: %v", err)
	}

	if response.Food.Quantity != 3 {
		t.Errorf("quantidade = %d, esperado as porções somadas (3)", response.Food.Quantity)
	}
	if got, want := mealQuantities(t, mealID), map[uint]int{fish: 3}; !reflect.DeepEqual(got, want) {
		t.Errorf("refeição = %v, esperado %v", got, want)
	}
}

func TestSubstituteMealFoodRejects(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)
	other := newFixture(t, 0)
	meat := prescribeFood(t, f, "Carne")
	fish := prescribeFood(t, f, "Peixe")
	chicken := prescribeFood(t, f, "Frango")
	if err := addFoodSubstitutes(f.nutritionistID, f.patientID, meat, []uint{fish}); err != nil {
		t.Fatalf("ligando substituição: %v", err)
	}
	mealID := newSubstitutionMeal(t, f.patientID, map[uint]int{meat: 1})

	for name, tc := range map[string]struct {
		userID  uint
		request SubstituteMealFoodRequest
		want    error
	}{
		"refeição de outro paciente": {other.patientID, SubstituteMealFoodRequest{MealID: mealID, FoodID: meat, SubstituteID: fish}, errSwapMealNotFound},
		"alimento fora da refeição":  {f.patientID, SubstituteMealFoodRequest{MealID: mealID, FoodID: fish, SubstituteID: meat}, errSwapFoodNotInMeal},
		"sem ligação":                {f.patientID, SubstituteMealFoodRequest{MealID: mealID, FoodID: meat, SubstituteID: chicken}, errSwapNotSubstitute},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := substituteMealFood(tc.userID, tc.request); !errors.Is(err, tc.want) {
				t.Errorf("erro = %v, esperado %v", err, tc.want)
			}
		})
	}

	if got, want := mealQuantities(t, mealID), map[uint]int{meat: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("a refeição não deveria mudar: %v, esperado %v", got, want)
	}
}
