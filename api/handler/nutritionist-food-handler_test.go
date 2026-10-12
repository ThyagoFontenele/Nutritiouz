package handler

import (
	"reflect"
	"testing"

	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

func TestValidatePrescribedMealTypesRequiresOne(t *testing.T) {
	for name, in := range map[string][]schemas.MealType{
		"nil":   nil,
		"vazio": {},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := validatePrescribedMealTypes(in); err == nil {
				t.Error("alimento do nutricionista sem refeição deveria ser recusado")
			}
		})
	}
}

func TestValidatePrescribedMealTypesRejectsInvalid(t *testing.T) {
	if _, err := validatePrescribedMealTypes([]schemas.MealType{schemas.MealTypeLunch, 9}); err == nil {
		t.Error("tipo de refeição fora de 1..4 deveria ser recusado")
	}
}

func TestValidatePrescribedMealTypesDeduplicates(t *testing.T) {
	got, err := validatePrescribedMealTypes([]schemas.MealType{
		schemas.MealTypeDinner, schemas.MealTypeLunch, schemas.MealTypeDinner,
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	want := []schemas.MealType{schemas.MealTypeDinner, schemas.MealTypeLunch}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("refeições = %v, esperado %v", got, want)
	}
}
