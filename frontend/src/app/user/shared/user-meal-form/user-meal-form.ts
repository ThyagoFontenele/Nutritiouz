import { FormControl, FormGroup } from "@angular/forms";
import { MealType } from "../../../shared/meal-type";
import { FoodForm } from "../../../shared/food-form";

export interface UserMealForm {
  mealType: FormControl<MealType | null>;
  food: FormGroup<FoodForm>;
}
