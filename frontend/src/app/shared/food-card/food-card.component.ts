import { CommonModule } from '@angular/common';
import { Component, inject, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { MatSnackBarRef, TextOnlySnackBar } from '@angular/material/snack-bar';
import { UserMealFormComponent } from '../../user/user-meal-form/user-meal-form.component';
import { AiService, FoodReplaceResponse, FoodReplacement } from '../ai.service';
import { ConfirmationDialogComponent } from '../confirmation-dialog/confirmation-dialog.component';
import { Food } from '../food';
import { FoodReplaceDialogComponent } from '../food-replace-dialog/food-replace-dialog.component';
import { FoodAiResultDialogComponent } from '../food-ai-result-dialog/food-ai-result-dialog.component';
import { MealType } from '../meal-type';
import { MatDialog } from '@angular/material/dialog';
import { UserMealService } from '../../user/user-meal.service';
import { SnackbarService } from '../snackbar.service';
import { UserMealStore } from '../user-meal.store';
import { MatIcon } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
import { MatDivider } from '@angular/material/divider';
import { NutrientItemComponent } from '../nutrient-item/nutrient-item.component';

@Component({
  selector: 'app-food-card',
  templateUrl: './food-card.component.html',
  styleUrl: './food-card.component.scss',
  imports: [
    CommonModule,
    MatCardModule,
    MatIcon,
    MatMenuModule,
    MatDivider,
    NutrientItemComponent,
  ],
})
export class FoodCardComponent {
  readonly dialog = inject(MatDialog);
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly #aiService = inject(AiService);
  readonly mealStore = inject(UserMealStore);

  food = input.required<Food>();
  mealId = input<number>();
  mealType = input<MealType>();
  editable = input(true);

  openFoodDialog(food?: Food): void {
    this.dialog.open(UserMealFormComponent, {
      data: { 
        food: food ?? this.food(),
        mealId: this.mealId(),
        mealType: this.mealType()
      }
    });
  }

  confirmDeleteFood(): void {
    const dialogRef = this.dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Excluir alimento',
        message: `<p>Tem certeza que deseja excluir "<span class="font-weight-bold">${this.food().name}</span>"?</p>
        <p class="font-weight-bold">Esta ação não pode ser desfeita.</p>`,
        confirmText: 'Excluir',
        closeText: 'Cancelar'
      },
      width: '400px'
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (confirmed) {
        this.deleteFood(this.mealId()!, this.food().id!);
      }
    });
  }

  private deleteFood(mealId: number, foodId: number): void {
    this.#userMealService.removeFood(mealId, foodId).subscribe({
      next: () => {
        this.mealStore.removeFood(mealId, foodId);
        this.#snackbar.open('Alimento removido com sucesso');
      },
      error: () => {
        this.#snackbar.open('Erro ao remover alimento. Tente novamente mais tarde.');
      }
    });
  }

  openReplaceDialog(): void {
    const dialogRef = this.dialog.open(FoodReplaceDialogComponent, {
      data: { foodName: this.food().name },
      width: '400px'
    });

    dialogRef.afterClosed().subscribe(result => {
      if (!result) return;

      const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Gerando substituições com IA...', undefined, { duration: 0 });

      this.#aiService.replaceFood(this.food(), result.reason).subscribe({
        next: response => {
          snackRef.dismiss();
          this.openReplaceResultDialog(response);
        },
        error: () => {
          snackRef.dismiss();
          this.#snackbar.open('Erro ao gerar substituições. Tente novamente mais tarde.');
        }
      });
    });
  }

  private openReplaceResultDialog(response: FoodReplaceResponse): void {
    const dialogRef = this.dialog.open(FoodAiResultDialogComponent, {
      data: {
        title: 'Sugestões de substituição',
        explanation: response.explanation,
        items: response.substitutions,
      },
      width: '450px'
    });

    dialogRef.afterClosed().subscribe((selected: FoodReplacement | null) => {
      if (!selected) return;

      const replacementFood: Food = {
        id: this.food().id,
        name: selected.name,
        weight: selected.weight,
        calories: selected.calories,
        protein: selected.protein,
        carbs: selected.carbs,
        fats: selected.fats,
        quantity: 1
      };

      this.openFoodDialog(replacementFood);
    });
  }
}
