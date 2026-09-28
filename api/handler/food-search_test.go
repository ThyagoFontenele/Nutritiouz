package handler

import (
	"fmt"
	"testing"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

func candidate(id uint, name string, weight int, uses int64, prescribed bool) foodSearchCandidate {
	return foodSearchCandidate{
		food:       schemas.UserFood{ID: id, Name: name, Weight: weight},
		uses:       uses,
		prescribed: prescribed,
	}
}

func resultIDs(foods []schemas.FoodDTO) []uint {
	ids := make([]uint, len(foods))
	for i, f := range foods {
		ids[i] = f.ID
	}
	return ids
}

func TestGroupFoodSearchResultsKeepsOneVariantPerName(t *testing.T) {
	got := groupFoodSearchResults([]foodSearchCandidate{
		candidate(1, "Arroz branco", 150, 2, false),
		candidate(2, "arroz  branco ", 140, 7, false), // o mais usado representa o nome
		candidate(3, "Arroz Branco", 160, 1, false),
		candidate(4, "Arroz integral", 120, 3, false),
	}, "arro", maxFoodSearchResults)

	if ids := resultIDs(got); len(ids) != 2 || ids[0] != 2 || ids[1] != 4 {
		t.Fatalf("esperava [2 4], veio %v", ids)
	}
}

func TestGroupFoodSearchResultsPrefersPrescribedVariant(t *testing.T) {
	got := groupFoodSearchResults([]foodSearchCandidate{
		candidate(1, "Arroz branco", 150, 9, false),
		candidate(2, "Arroz branco", 100, 0, true),
	}, "arroz", maxFoodSearchResults)

	if len(got) != 1 || got[0].ID != 2 || !got[0].ByNutritionist {
		t.Fatalf("esperava só o prescrito (id 2, byNutritionist), veio %+v", got)
	}
}

func TestGroupFoodSearchResultsBreaksUsageTieByRecency(t *testing.T) {
	older := candidate(1, "Feijão", 100, 3, false)
	older.lastUsed = time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	newer := candidate(2, "Feijão", 80, 3, false)
	newer.lastUsed = time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC)

	got := groupFoodSearchResults([]foodSearchCandidate{older, newer}, "fei", maxFoodSearchResults)
	if len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("esperava o usado mais recentemente (id 2), veio %v", resultIDs(got))
	}
}

func TestGroupFoodSearchResultsRanksPrefixMatchesFirst(t *testing.T) {
	got := groupFoodSearchResults([]foodSearchCandidate{
		candidate(1, "Feijão com arroz", 200, 10, false),
		candidate(2, "Arroz branco", 150, 1, false),
		candidate(3, "Arroz integral", 120, 4, false),
	}, "Arroz", maxFoodSearchResults)

	// Os que começam com o termo vêm antes, mesmo o outro sendo mais usado; entre
	// eles, o mais usado primeiro.
	if ids := resultIDs(got); len(ids) != 3 || ids[0] != 3 || ids[1] != 2 || ids[2] != 1 {
		t.Fatalf("esperava [3 2 1], veio %v", ids)
	}
}

func TestGroupFoodSearchResultsCapsResults(t *testing.T) {
	candidates := make([]foodSearchCandidate, 0, 8)
	for i := 1; i <= 8; i++ {
		candidates = append(candidates, candidate(uint(i), fmt.Sprintf("Arroz %d", i), 100, 0, false))
	}

	if got := groupFoodSearchResults(candidates, "arroz", maxFoodSearchResults); len(got) != maxFoodSearchResults {
		t.Fatalf("esperava %d resultados, veio %d", maxFoodSearchResults, len(got))
	}
}

// Contra o banco: o escopo (comidos + prescritos, sem o fantasma do
// created_by) e o agrupamento das porções do mesmo alimento.
func TestSearchAccessibleFoodsGroupsVariantsAndScopesByUsage(t *testing.T) {
	requireDB(t)
	f := newMealFixture(t)

	var eaten schemas.UserFood
	if err := db.Table(tables.UserFood).First(&eaten, f.eatenFoodID).Error; err != nil {
		t.Fatalf("lendo alimento da fixture: %v", err)
	}

	// Outra porção do mesmo alimento, comida em duas refeições: passa a ser a
	// mais usada e deve representar o nome sozinha.
	variant := schemas.UserFood{
		Name: eaten.Name, Weight: 150, Calories: 195, Protein: 4, Carbs: 42,
		CreatedBy: f.userID, CreatedAt: time.Now().UTC(),
	}
	if err := db.Table(tables.UserFood).Create(&variant).Error; err != nil {
		t.Fatalf("criando variação: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.UserFood).Where("id = ?", variant.ID).Delete(&schemas.UserFood{})
	})

	lunch := schemas.UserDayMeal{Type: schemas.MealTypeLunch, UserID: f.userID, Day: f.day}
	if err := db.Table(tables.UserDayMeal).Create(&lunch).Error; err != nil {
		t.Fatalf("criando almoço: %v", err)
	}
	t.Cleanup(func() {
		db.Table(tables.MealFood).Where("meal_id = ?", lunch.ID).Delete(&schemas.MealFood{})
		db.Table(tables.UserDayMeal).Where("id = ?", lunch.ID).Delete(&schemas.UserDayMeal{})
	})
	for _, mealID := range []uint{f.mealID, lunch.ID} {
		if err := db.Table(tables.MealFood).Create(&schemas.MealFood{MealID: mealID, FoodID: variant.ID, Quantity: 1}).Error; err != nil {
			t.Fatalf("vinculando variação: %v", err)
		}
	}
	t.Cleanup(func() {
		db.Table(tables.MealFood).Where("food_id = ?", variant.ID).Delete(&schemas.MealFood{})
	})

	// A fixture sufixa todos os nomes com o mesmo número; buscar por ele traz
	// só os alimentos deste teste.
	var unique string
	if _, err := fmt.Sscanf(eaten.Name, "Arroz %s", &unique); err != nil {
		t.Fatalf("nome inesperado na fixture: %q", eaten.Name)
	}

	foods, err := searchAccessibleFoods(f.userID, unique)
	if err != nil {
		t.Fatalf("searchAccessibleFoods: %v", err)
	}

	byID := make(map[uint]schemas.FoodDTO, len(foods))
	for _, food := range foods {
		byID[food.ID] = food
	}

	if _, ok := byID[variant.ID]; !ok {
		t.Error("a porção mais usada deveria representar o nome")
	}
	if _, ok := byID[f.eatenFoodID]; ok {
		t.Error("a outra porção do mesmo nome não deveria aparecer")
	}
	if food, ok := byID[f.prescribedFoodID]; !ok || !food.ByNutritionist {
		t.Error("alimento prescrito deveria aparecer com byNutritionist")
	}
	if _, ok := byID[f.unprescribedButEatenFoodID]; !ok {
		t.Error("alimento do nutricionista comido e sem prescrição deveria aparecer")
	}
	if _, ok := byID[f.ghostFoodID]; ok {
		t.Error("alimento nunca comido não deveria aparecer só por created_by coincidir")
	}
}
