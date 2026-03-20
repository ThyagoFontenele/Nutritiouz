import { Food } from "./food";
import { MealType } from "./meal-type";

export interface UserMealFood {
  day?: string;
  mealType: MealType;
  mealId?: number;
  food: Food;
}
