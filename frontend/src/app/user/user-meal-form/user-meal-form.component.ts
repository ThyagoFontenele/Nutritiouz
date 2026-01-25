import { Component, inject, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatDatepickerModule } from '@angular/material/datepicker';

import { UserMealService } from '../user-meal.service';
import { SnackbarService } from '../../shared/snackbar.service';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { UserMealForm } from './user-meal-form';
import { UserMealStore } from '../../shared/user-meal.store';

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
  readonly #dialogRef = inject(MatDialogRef<UserMealFormComponent>);

  readonly mealStore = inject(UserMealStore);

  mealForm = this.#fb.group<UserMealForm>({
    mealType: new FormControl(null, [Validators.required]),
    day: new FormControl(null),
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
      const formValue = this.mealForm.getRawValue();

      this.#userMealService.addFood(formValue).subscribe({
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
}
