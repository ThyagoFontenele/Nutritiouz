import { MealType } from "../shared/meal-type";
import { Food } from "../shared/food";

export interface UserMeal {
  id?: number;
  type: MealType;
  foods: Food[];
  day: Date;
  label?: string;
  calories?: number;
}
