import { Component, DestroyRef, inject } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';

import { Food } from '../../../shared/food';
import { PortionScaler } from '../../../shared/portion-scaler';

export interface FoodEditDialogData {
  food: Food;
}

/**
 * Edita um alimento só em memória e devolve o resultado no `close`. Diferente
 * do UserMealFormComponent, não salva nada: quem abre decide o que fazer com o
 * alimento editado (ex.: a lista de alimentos da foto, salva toda de uma vez).
 */
@Component({
  selector: 'app-food-edit-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatFormFieldModule,
    MatInputModule,
    MatButtonModule,
  ],
  templateUrl: './food-edit-dialog.component.html',
  styleUrl: './food-edit-dialog.component.scss',
})
export class FoodEditDialogComponent {
  readonly #data = inject<FoodEditDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodEditDialogComponent, Food>);

  readonly form = new FormGroup({
    name: new FormControl(this.#data.food.name, { nonNullable: true, validators: [Validators.required, Validators.minLength(3)] }),
    weight: new FormControl(this.#data.food.weight, { nonNullable: true, validators: [Validators.required, Validators.min(1)] }),
    calories: new FormControl(this.#data.food.calories, { nonNullable: true, validators: [Validators.required, Validators.min(0)] }),
    protein: new FormControl(this.#data.food.protein, { nonNullable: true, validators: [Validators.required, Validators.min(0)] }),
    carbs: new FormControl(this.#data.food.carbs, { nonNullable: true, validators: [Validators.required, Validators.min(0)] }),
    fats: new FormControl(this.#data.food.fats, { nonNullable: true, validators: [Validators.required, Validators.min(0)] }),
    quantity: new FormControl(this.#data.food.quantity ?? 1, { nonNullable: true, validators: [Validators.required, Validators.min(1), Validators.max(999)] }),
  });

  // Ajustar o peso estimado pela IA recalcula os macros do item. Público: o
  // template mostra a dica.
  readonly portion = new PortionScaler(this.form.controls, inject(DestroyRef));

  constructor() {
    this.portion.setBase(this.#data.food);
  }

  preventDecimal(event: KeyboardEvent): void {
    if (['.', ',', 'e', 'E', '+', '-'].includes(event.key)) {
      event.preventDefault();
    }
  }

  cancel(): void {
    this.#dialogRef.close();
  }

  confirm(): void {
    if (this.form.invalid) {
      return;
    }

    const value = this.form.getRawValue();
    this.#dialogRef.close({ ...this.#data.food, ...value, name: value.name.trim() });
  }
}
