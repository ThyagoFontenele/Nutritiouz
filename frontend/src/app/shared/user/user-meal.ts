import { MealType } from "./meal-type";
import { Food } from "./user-food";

export interface UserMeal {
  id?: number;
  type: MealType;
  food: Food[];
  day: Date;
}
