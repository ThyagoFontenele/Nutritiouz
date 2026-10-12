import { MealType } from './meal-type';

export interface MealCalorieGoal {
  mealType: MealType;
  calories: number;
}

/**
 * Limites definidos pelo nutricionista. `null` e refeição ausente em `meals`
 * querem dizer "não definido": o app do paciente esconde o que não foi definido.
 */
export interface NutritionGoals {
  /**
   * Só leitura: a soma dos limites das quatro refeições, calculada no backend.
   * Fica `null` enquanto alguma refeição não tiver limite, e aí o paciente usa
   * a própria estimativa. O valor enviado no PUT é ignorado.
   */
  dailyCalories: number | null;
  protein: number | null;
  carbs: number | null;
  fats: number | null;
  meals: MealCalorieGoal[];
}

export const EMPTY_NUTRITION_GOALS: NutritionGoals = {
  dailyCalories: null,
  protein: null,
  carbs: null,
  fats: null,
  meals: [],
};

/** Meta de kcal de uma refeição, ou `null` quando não há. */
export function mealCalorieGoal(goals: NutritionGoals | null, type: MealType): number | null {
  return goals?.meals.find(meal => meal.mealType === type)?.calories ?? null;
}

/**
 * Copia as metas trocando a de uma refeição. `calories` nulo remove a meta.
 * Mantém as refeições na ordem do tipo, como o backend devolve.
 */
export function withMealCalorieGoal(goals: NutritionGoals, type: MealType, calories: number | null): NutritionGoals {
  const meals = goals.meals.filter(meal => meal.mealType !== type);
  if (calories !== null) {
    meals.push({ mealType: type, calories });
  }
  meals.sort((a, b) => a.mealType - b.mealType);
  return { ...goals, meals };
}
