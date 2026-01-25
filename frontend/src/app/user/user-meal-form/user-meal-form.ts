import { FormControl, FormGroup } from "@angular/forms";
import { MealType } from "../../shared/meal-type";

export interface UserMealForm {
  mealType: FormControl<MealType | null>;
  day: FormControl<string | null>;
  food: FormGroup<{
    id: FormControl<number | null>;
    name: FormControl<string | null>;
    weight: FormControl<number | null>;
    calories: FormControl<number | null>;
    protein: FormControl<number | null>;
    carbs: FormControl<number | null>;
    fats: FormControl<number | null>;
    quantity: FormControl<number | null>;
  }>
}
