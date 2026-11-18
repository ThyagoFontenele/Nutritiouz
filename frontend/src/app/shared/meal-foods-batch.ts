import { Food } from './food';
import { MealType } from './meal-type';

/**
 * Item do registro em lote. Só id e quantidade: o endpoint de lote nunca cria
 * alimento, todos vêm do catálogo já cadastrado.
 */
export interface MealFoodsBatchItem {
  id: number;
  quantity: number;
}

export interface MealFoodsBatchRequest {
  day?: string;
  mealType: MealType;
  foods: MealFoodsBatchItem[];
}

/**
 * Item do registro em lote de alimentos NOVOS (ex.: vindos da foto). Leva nome
 * e macros; o backend reaproveita um alimento idêntico que o usuário já tenha.
 */
export interface NewMealFoodsBatchItem {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  quantity: number;
}

export interface NewMealFoodsBatchRequest {
  day?: string;
  mealType: MealType;
  foods: NewMealFoodsBatchItem[];
  /** draftId da análise por foto ou descrição que originou os alimentos. */
  aiDraftId?: number;
}

export interface MealFoodsBatchResponse {
  mealId: number;
  /** Formato YYYY-MM-DD, como o backend devolve. */
  day: string;
  mealType: MealType;
  foods: Food[];
}
