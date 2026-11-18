import { Component, computed, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialog,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatSelectModule } from '@angular/material/select';

import { Food } from '../../../shared/food';
import { FoodCardComponent } from '../../../shared/food-card/food-card.component';
import { MEAL_TYPE_OPTIONS, MealType } from '../../../shared/meal-type';
import { SnackbarService } from '../../../shared/snackbar.service';
import { UserMealStore } from '../../../shared/user-meal.store';
import { UserMealService } from '../../user-meal.service';
import { FoodEditDialogComponent, FoodEditDialogData } from '../food-edit-dialog/food-edit-dialog.component';

/** De onde vieram os alimentos: o topo da revisão mostra a foto ou a descrição. */
export type FoodBatchSource =
  /** imageUrl é o object URL da foto já reduzida; quem abre a dialog o revoga ao fechar. */
  | { kind: 'photo'; imageUrl: string }
  /** text é a descrição que o usuário escreveu ou ditou. */
  | { kind: 'text'; text: string };

export interface FoodBatchResultDialogData {
  source: FoodBatchSource;
  foods: Food[];
  explanation: string;
  day: string;
  /** Rascunho da análise; ao salvar, ela entra no histórico de IA do nutricionista. */
  aiDraftId?: number;
}

/**
 * Revisão do registro por foto ou por texto: mostra a origem (foto ou
 * descrição) e cada alimento que a IA separou. O usuário escolhe a refeição,
 * ajusta ou remove itens e salva tudo de uma vez. Nada é gravado antes do
 * "Salvar"; "Descartar" só fecha. Só o que é salvo entra no histórico de IA
 * que o nutricionista vê.
 */
@Component({
  selector: 'app-food-batch-result-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatSelectModule,
    MatIconModule,
    MatProgressSpinnerModule,
    FoodCardComponent,
  ],
  templateUrl: './food-batch-result-dialog.component.html',
  styleUrl: './food-batch-result-dialog.component.scss',
})
export class FoodBatchResultDialogComponent {
  readonly data = inject<FoodBatchResultDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodBatchResultDialogComponent, boolean>);
  readonly #dialog = inject(MatDialog);
  readonly #userMealService = inject(UserMealService);
  readonly #mealStore = inject(UserMealStore);
  readonly #snackbar = inject(SnackbarService);

  readonly mealTypeOptions = MEAL_TYPE_OPTIONS;
  readonly source = this.data.source;
  readonly isText = this.source.kind === 'text';

  readonly foods = signal<Food[]>(this.data.foods.map(food => ({ ...food, quantity: food.quantity ?? 1 })));
  readonly saving = signal(false);

  // Sem valor inicial de propósito: a refeição é escolha do usuário.
  readonly mealType = new FormControl<MealType | null>(null, Validators.required);
  readonly #mealTypeValue = toSignal(this.mealType.valueChanges, { initialValue: this.mealType.value });

  readonly totalCalories = computed(() =>
    this.foods().reduce((total, food) => total + food.calories * (food.quantity ?? 1), 0)
  );

  readonly canSave = computed(() => !!this.#mealTypeValue() && this.foods().length > 0 && !this.saving());

  edit(index: number): void {
    const dialogRef = this.#dialog.open(FoodEditDialogComponent, {
      data: { food: this.foods()[index] } satisfies FoodEditDialogData,
    });

    dialogRef.afterClosed().subscribe((edited?: Food) => {
      if (!edited) return;
      this.foods.update(foods => foods.map((food, i) => (i === index ? edited : food)));
    });
  }

  remove(index: number): void {
    this.foods.update(foods => foods.filter((_, i) => i !== index));
  }

  discard(): void {
    this.#dialogRef.close(false);
  }

  save(): void {
    const mealType = this.mealType.value;
    if (!this.canSave() || !mealType) {
      this.mealType.markAsTouched();
      return;
    }

    this.saving.set(true);
    this.mealType.disable({ emitEvent: false });

    this.#userMealService.saveNewFoodsBatch({
      day: this.data.day,
      mealType,
      foods: this.foods().map(food => ({
        name: food.name,
        weight: food.weight,
        calories: food.calories,
        protein: food.protein,
        carbs: food.carbs,
        fats: food.fats,
        quantity: food.quantity ?? 1,
      })),
      aiDraftId: this.data.aiDraftId,
    }).subscribe({
      next: response => {
        this.#mealStore.addFoods(response.mealType, response.mealId, response.day, response.foods);
        this.#snackbar.open('Refeição registrada com sucesso');
        this.#dialogRef.close(true);
      },
      error: (e: HttpErrorResponse) => {
        this.saving.set(false);
        this.mealType.enable({ emitEvent: false });
        const message = e.status === 400 && e.error?.message
          ? e.error.message
          : 'Erro ao registrar a refeição. Tente novamente.';
        this.#snackbar.open(message);
      },
    });
  }
}
