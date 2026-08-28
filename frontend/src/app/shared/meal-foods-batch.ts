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

export interface MealFoodsBatchResponse {
  mealId: number;
  /** Formato YYYY-MM-DD, como o backend devolve. */
  day: string;
  mealType: MealType;
  foods: Food[];
}
