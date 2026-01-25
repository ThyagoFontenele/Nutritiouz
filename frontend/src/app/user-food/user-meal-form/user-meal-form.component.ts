import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatDatepickerModule } from '@angular/material/datepicker';
import { MatSnackBar } from '@angular/material/snack-bar';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { UserMealService } from '../../shared/user/user-meal.service';
import { AddFoodToMeal } from '../../shared/user/add-food-to-meal';
import { MealType } from '../../shared/user/meal-type';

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
    NutritiouzToolbarComponent
  ],
  templateUrl: './user-meal-form.component.html',
  styleUrls: ['./user-meal-form.component.scss']
})
export class UserMealFormComponent {
  private fb = inject(FormBuilder);
  private router = inject(Router);
  private userMealService = inject(UserMealService);
  private snackbar = inject(MatSnackBar);

  mealForm: FormGroup = this.fb.group({
    mealType: [null, [Validators.required]],
    day: [null],
    name: ['', [Validators.required, Validators.minLength(3)]],
    weight: [null, [Validators.required, Validators.min(1)]],
    calories: [null, [Validators.required, Validators.min(0)]],
    protein: [null, [Validators.required, Validators.min(0)]],
    carbs: [null, [Validators.required, Validators.min(0)]],
    fats: [null, [Validators.required, Validators.min(0)]]
  });

  onSubmit(): void {
    if (this.mealForm.valid) {
      const formValue = this.mealForm.value;

      const request: AddFoodToMeal = {
        mealType: formValue.mealType as MealType,
        day: '',
        quantity: 1,
        food: {
          id: 0, // ID 0 indica que é um novo alimento
          name: formValue.name,
          weight: formValue.weight,
          calories: formValue.calories,
          protein: formValue.protein,
          carbs: formValue.carbs,
          fats: formValue.fats
        }
      };

      this.userMealService.addFood(request).subscribe({
        next: () => {
          this.snackbar.open('Refeição registrada com sucesso', 'OK', { duration: 3000 });
          this.router.navigate(['/home']);
        },
        error: () => {
          this.snackbar.open('Erro ao registrar refeição. Tente novamente.', 'OK', { duration: 3000 });
        }
      });
    }
  }

  onCancel(): void {
    this.router.navigate(['/home']);
  }
}
