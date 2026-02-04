import { Component, inject, OnInit, computed, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatProgressBarModule } from '@angular/material/progress-bar';

import { UserMealService } from '../user-meal.service';
import { SnackbarService } from '../../shared/snackbar.service';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { UserMealForm } from './user-meal-form';
import { UserMealStore } from '../../shared/user-meal.store';
import { AiService } from '../../shared/ai.service';
import { UserMealFood } from '../../shared/user-meal-food';
import { ActivatedRoute } from '@angular/router';

@Component({
  selector: 'app-user-meal-form',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
    MatIconModule,
    MatSelectModule,
    MatDatepickerModule,
    MatProgressBarModule,
    MatDialogContent,
    MatDialogActions,
    MatDialogTitle
  ],
  templateUrl: './user-meal-form.component.html',
  styleUrls: ['./user-meal-form.component.scss']
})
export class UserMealFormComponent implements OnInit {
  readonly #fb = inject(FormBuilder);
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly #aiService = inject(AiService);
  readonly #dialogRef = inject(MatDialogRef<UserMealFormComponent>);
  readonly #route = inject(ActivatedRoute);

  readonly mealStore = inject(UserMealStore);

  mealForm = this.#fb.group<UserMealForm>({
    mealType: new FormControl(null, [Validators.required]),
    food: this.#fb.group({
      id: new FormControl<number | null>(null),
      name: new FormControl<string | null>(null, [Validators.required, Validators.minLength(3)]),
      weight: new FormControl<number | null>(null, [Validators.required, Validators.min(1)]),
      calories: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      protein: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      carbs: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      fats: new FormControl<number | null>({ value: null, disabled: true }, [Validators.required, Validators.min(0)]),
      quantity: new FormControl<number | null>(1),
    })
  });

  readonly foodName = toSignal(this.mealForm.controls.food.controls.name.valueChanges, {
    initialValue: this.mealForm.controls.food.controls.name.value
  });

  readonly foodWeight = toSignal(this.mealForm.controls.food.controls.weight.valueChanges, {
    initialValue: this.mealForm.controls.food.controls.weight.value
  });

  readonly canFetchNutrients = computed(() => {
    const name = this.foodName();
    const weight = this.foodWeight();
    return !!(name && name.length >= 3 && weight && weight > 0);
  });

  readonly isLoadingNutrients = signal(false);
  readonly fetchedNutrients = signal(false);

  ngOnInit(): void {
    const foodGroup = this.mealForm.get('food');
    const nameControl = foodGroup?.get('name');
    const weightControl = foodGroup?.get('weight');
    const caloriesControl = foodGroup?.get('calories');
    const proteinControl = foodGroup?.get('protein');
    const carbsControl = foodGroup?.get('carbs');
    const fatsControl = foodGroup?.get('fats');

    const updateNutrientFields = () => {
      const hasName = nameControl?.value && nameControl.value.length >= 3;
      const hasWeight = weightControl?.value && weightControl.value > 0;

      if (hasName && hasWeight) {
        caloriesControl?.enable({ emitEvent: false });
        proteinControl?.enable({ emitEvent: false });
        carbsControl?.enable({ emitEvent: false });
        fatsControl?.enable({ emitEvent: false });
      } else {
        caloriesControl?.disable({ emitEvent: false });
        proteinControl?.disable({ emitEvent: false });
        carbsControl?.disable({ emitEvent: false });
        fatsControl?.disable({ emitEvent: false });
      }
    };

    nameControl?.valueChanges.subscribe(() => updateNutrientFields());
    weightControl?.valueChanges.subscribe(() => updateNutrientFields());
  }

  onSubmit(): void {
    if (this.mealForm.valid) {
      const formValue = this.mealForm.controls.food.getRawValue()

      const userMealFood: UserMealFood = {
        day: this.#route.snapshot.queryParamMap.get('date') ?? '',
        mealType: this.mealForm.controls.mealType.value!,
        food: {
          id: 0,
          name: formValue.name!,
          weight: formValue.weight!,
          calories: formValue.calories!,
          protein: formValue.protein!,
          carbs: formValue.carbs!,
          fats: formValue.fats!,
          quantity: formValue.quantity!
        }
      }

      this.#userMealService.addFood(userMealFood).subscribe({
        next: result => {
          this.#snackbar.open('Refeição registrada');
          this.#dialogRef.close();
          this.mealStore.addFood(result.mealType, result.food);
        },
        error: () => {
          this.#snackbar.open('Erro ao registrar refeição', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.onSubmit());
        }
      });
    }
  }

  onCancel(): void {
    this.#dialogRef.close();
  }

  preventDecimal(event: KeyboardEvent): void {
    const invalidChars = ['.', ',', 'e', 'E', '+', '-'];
    if (invalidChars.includes(event.key)) {
      event.preventDefault();
    }
  }

  onFetchNutrients(): void {
    if (!this.canFetchNutrients()) return;

    const foodGroup = this.mealForm.get('food');
    const caloriesControl = foodGroup?.get('calories');
    const proteinControl = foodGroup?.get('protein');
    const carbsControl = foodGroup?.get('carbs');
    const fatsControl = foodGroup?.get('fats');

    caloriesControl?.setValue(0);
    proteinControl?.setValue(0);
    carbsControl?.setValue(0);
    fatsControl?.setValue(0);

    caloriesControl?.disable();
    proteinControl?.disable();
    carbsControl?.disable();
    fatsControl?.disable();

    this.isLoadingNutrients.set(true);


    this.#aiService.fetchNutrients(this.foodName()!, this.foodWeight()!).subscribe({
      next: (nutrients) => {
        this.mealForm.patchValue({ food: nutrients });
        caloriesControl?.enable();
        proteinControl?.enable();
        carbsControl?.enable();
        fatsControl?.enable();
        this.isLoadingNutrients.set(false);
        this.fetchedNutrients.set(true);
      },
      error: () => {
        this.#snackbar.open('Erro ao buscar nutrientes');
        this.isLoadingNutrients.set(false);
      }
    });
  }
}
