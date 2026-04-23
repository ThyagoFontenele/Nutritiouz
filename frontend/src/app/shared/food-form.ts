import { FormControl } from "@angular/forms";

export interface FoodForm {
    id: FormControl<number | null>;
    name: FormControl<string | null>;
    weight: FormControl<number | null>;
    calories: FormControl<number | null>;
    protein?: FormControl<number | null>;
    carbs?: FormControl<number | null>;
    fats?: FormControl<number | null>;
    quantity?: FormControl<number | null>;
}
