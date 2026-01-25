import { Component, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatSelectModule } from '@angular/material/select';
import { MatDatepickerModule } from '@angular/material/datepicker';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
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
    NutritiouzToolbarComponent,
    MatDialogContent,
    MatDialogActions,
    MatDialogTitle
  ],
  templateUrl: './user-meal-form.component.html',
  styleUrls: ['./user-meal-form.component.scss']
})
export class UserMealFormComponent {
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
      calories: new FormControl<number | null>(null, [Validators.required, Validators.min(0)]),
      protein: new FormControl<number | null>(null, [Validators.required, Validators.min(0)]),
      carbs: new FormControl<number | null>(null, [Validators.required, Validators.min(0)]),
      fats: new FormControl<number | null>(null, [Validators.required, Validators.min(0)]),
      quantity: new FormControl<number | null>(1),
    })
  });

  onSubmit(): void {
    if (this.mealForm.valid) {
      const formValue = this.mealForm.value;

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
