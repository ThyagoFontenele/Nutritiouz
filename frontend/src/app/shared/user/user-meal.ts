import { MealType } from "./meal-type";
import { Food } from "./user-food";

export interface UserMeal {
  id?: number;
  type: MealType;
  foods: Food[];
  day: Date;
  label?: string;
  calories?: number;
}
