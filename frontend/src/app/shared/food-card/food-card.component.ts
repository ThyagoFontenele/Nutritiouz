import { CommonModule } from '@angular/common';
import { Component, effect, inject, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';
import { UserMealFormComponent } from '../../user/shared/user-meal-form/user-meal-form.component';
import { ConfirmationDialogComponent } from '../confirmation-dialog/confirmation-dialog.component';
import { Food } from '../food';
import { MealType } from '../meal-type';
import { MatDialog } from '@angular/material/dialog';
import { UserMealService } from '../../user/user-meal.service';
import { SnackbarService } from '../snackbar.service';
import { UserMealStore } from '../user-meal.store';
import { MatIcon } from '@angular/material/icon';
import { MatMenuModule } from '@angular/material/menu';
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
    NutrientItemComponent,
  ],
})
export class FoodCardComponent {
  readonly dialog = inject(MatDialog);
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly mealStore = inject(UserMealStore);

  food = input.required<Food>();
  quantity = 1;
  mealId = input<number>();
  mealType = input<MealType>();
  editable = input(true);
  date = input<string>('');

  constructor() {
    effect(() => {
      this.quantity = this.food().quantity || 1;
    })
  }

  openFoodDialog(food?: Food): void {
    this.dialog.open(UserMealFormComponent, {
      data: { 
        day: this.date(),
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
}
