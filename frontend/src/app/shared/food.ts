import { MealType } from './meal-type';

export interface Food {
  id?: number;
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  quantity?: number;
  byNutritionist?: boolean;
  /** Tags de refeição definidas pelo nutricionista. */
  mealTypes?: MealType[];
  /** Refeições em que o próprio paciente já registrou o alimento (derivado do uso). */
  usedInMealTypes?: MealType[];
  /**
   * Alimentos que o nutricionista ligou a este como substituições, só na lista
   * de alimentos do paciente vista por ele. Ausente quando não há nenhum.
   */
  substituteIds?: number[];
}
