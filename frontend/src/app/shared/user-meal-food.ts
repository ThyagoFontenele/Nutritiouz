import { Food } from "./food";
import { MealType } from "./meal-type";

export interface UserMealFood {
  day?: string;
  mealType: MealType;
  mealId?: number;
  food: Food;
  /** Só na resposta: o item que saiu da refeição porque a edição virou uma nova porção. */
  replacedFoodId?: number;
}
