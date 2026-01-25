import { MealType } from "./meal-type";
import { Food } from "./user-food";

export interface AddFoodToMeal {
  mealType: MealType;
  day?: string;
  quantity: number;
  food: Food;
}
