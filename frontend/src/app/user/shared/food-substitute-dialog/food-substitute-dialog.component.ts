import { Component, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import { Food } from '../../../shared/food';
import { FoodCardComponent } from '../../../shared/food-card/food-card.component';
import { SnackbarService } from '../../../shared/snackbar.service';
import { UserMealStore } from '../../../shared/user-meal.store';
import { UserMealService } from '../../user-meal.service';

export interface FoodSubstituteDialogData {
  mealId: number;
  /** O alimento da refeição, com as porções registradas. */
  food: Food;
  /** As substituições que o nutricionista definiu para ele. */
  substitutes: Food[];
}

/**
 * Troca um alimento da refeição por uma das substituições que o nutricionista
 * definiu. Cada opção aparece como o card do alimento, já com as porções do
 * que sai, para o paciente ver o que vai ficar na refeição. Grava ao confirmar
 * e atualiza a store, como a seleção em lote.
 */
@Component({
  selector: 'app-food-substitute-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatIconModule,
    FoodCardComponent,
  ],
  templateUrl: './food-substitute-dialog.component.html',
  styleUrl: './food-substitute-dialog.component.scss',
})
export class FoodSubstituteDialogComponent {
  readonly data = inject<FoodSubstituteDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodSubstituteDialogComponent>);
  readonly #userMealService = inject(UserMealService);
  readonly #mealStore = inject(UserMealStore);
  readonly #snackbar = inject(SnackbarService);

  readonly portions = this.data.food.quantity || 1;

  /** As porções passam para o substituto, então o card já as mostra. */
  readonly options: Food[] = this.data.substitutes.map(food => ({ ...food, quantity: this.portions }));

  readonly selectedId = signal<number | null>(null);
  readonly saving = signal(false);

  select(id: number | undefined): void {
    if (id !== undefined && !this.saving()) {
      this.selectedId.set(id);
    }
  }

  close(): void {
    this.#dialogRef.close();
  }

  confirm(): void {
    const substituteId = this.selectedId();
    if (substituteId === null || this.saving()) return;

    this.saving.set(true);

    this.#userMealService.substituteFood({
      mealId: this.data.mealId,
      foodId: this.data.food.id!,
      substituteId,
    }).subscribe({
      next: response => {
        this.#mealStore.replaceFood(response.mealId, response.replacedFoodId, response.food);
        this.#snackbar.open('Alimento substituído');
        this.#dialogRef.close();
      },
      error: () => {
        this.saving.set(false);
        this.#snackbar.open('Erro ao substituir o alimento. Tente novamente.');
      },
    });
  }
}
