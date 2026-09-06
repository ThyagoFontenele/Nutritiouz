package schemas

import (
	"encoding/json"
	"strings"
	"testing"
)

// Regressão: MealType é uint8, então []MealType é []byte e o encoding/json o
// serializaria como string base64 ("AQ=="), quebrando o frontend. MealTypeList
// existe justamente para forçar um array JSON de inteiros.

func TestMealTypeListMarshalsAsNumbers(t *testing.T) {
	got, err := json.Marshal(MealTypeList{MealTypeBreakfast, MealTypeDinner})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != "[1,4]" {
		t.Fatalf("esperava [1,4], veio %s", got)
	}
}

func TestMealTypeListMarshalsEmptyAsArrayNotNull(t *testing.T) {
	got, err := json.Marshal(MealTypeList(nil))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != "[]" {
		t.Fatalf("esperava [], veio %s", got)
	}
}

func TestMealTypeListUnmarshalsFromNumbers(t *testing.T) {
	var l MealTypeList
	if err := json.Unmarshal([]byte("[2,3]"), &l); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(l) != 2 || l[0] != MealTypeLunch || l[1] != MealTypeSnack {
		t.Fatalf("esperava [Lunch, Snack], veio %v", l)
	}
}

func TestFoodDTOMarshalsMealTypesAsArray(t *testing.T) {
	dto := FoodDTO{ID: 1, MealTypes: MealTypeList{MealTypeBreakfast}}
	got, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(got), `"mealTypes":[1]`) {
		t.Fatalf("esperava mealTypes:[1], veio %s", got)
	}
}
