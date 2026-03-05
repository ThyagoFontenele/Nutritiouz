import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatButtonModule } from '@angular/material/button';
import { MatMenuModule } from '@angular/material/menu';
import { MatIconModule } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';

import { CustomSpinnerComponent } from '../../shared/custom-spinner/custom-spinner.component';
import { UserMealService } from '../user-meal.service';
import { SnackbarService } from '../../shared/snackbar.service';
import { MatAccordion, MatExpansionModule } from '@angular/material/expansion';
import { MatBadgeModule } from '@angular/material/badge';
import { MatDialog } from '@angular/material/dialog';
import { UserMealFormComponent } from '../user-meal-form/user-meal-form.component';
import { UserMealStore } from '../../shared/user-meal.store';
import { AppContext } from '../../app-context';
import { DatapickerChipComponent } from '../../shared/datapicker-chip/datapicker-chip.component';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { ActivatedRoute, Router } from '@angular/router';
import { MealType } from '../../shared/meal-type';
import { Food } from '../../shared/food';
import { ConfirmationDialogComponent } from '../../shared/confirmation-dialog/confirmation-dialog.component';
import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { AiService, FoodReplacement } from '../../shared/ai.service';
import { FoodReplaceDialogComponent } from '../../shared/food-replace-dialog/food-replace-dialog.component';
import { FoodReplaceResultDialogComponent } from '../../shared/food-replace-result-dialog/food-replace-result-dialog.component';
import { MatSnackBarRef, TextOnlySnackBar } from '@angular/material/snack-bar';
import { LoginService } from '../../login/login.service';

@Component({
  selector: 'app-user-day',
  imports: [
    CommonModule,
    MatIconModule,
    CustomSpinnerComponent,
    MatCardModule,
    MatExpansionModule,
    MatAccordion,
    MatBadgeModule,
    MatButtonModule,
    MatMenuModule,
    MatProgressSpinnerModule,
    MatDividerModule,
    DatapickerChipComponent,
    NutritiouzToolbarComponent
  ],
  templateUrl: './user-day.component.html',
  styleUrl: './user-day.component.scss',
})
export class UserDayComponent implements OnInit {
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly #aiService = inject(AiService);
  readonly mealStore = inject(UserMealStore);
  readonly #app = inject(AppContext);
  readonly dialog = inject(MatDialog);
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);
  readonly #loginService = inject(LoginService);

  dailyTarget = this.#app.user!.caloriesTarget;
  
  getMealIcon(type: MealType): string {
    switch (type) {
      case MealType.Breakfast:
        return 'free_breakfast';
      case MealType.Lunch:
        return 'sunny';
      case MealType.Dinner:
        return 'bedtime';
      case MealType.Snack:
      default:
        return 'cookie';
    }
  }

  getMealClass(type: MealType): string {
    switch (type) {
      case MealType.Breakfast:
        return 'meal-breakfast';
      case MealType.Lunch:
        return 'meal-lunch';
      case MealType.Dinner:
        return 'meal-dinner';
      case MealType.Snack:
      default:
        return 'meal-snack';
    }
  }

  goToProfile(): void {
    this.#router.navigate(['/profile']);
  }

  confirmLogout(): void {
    const dialogRef = this.dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Sair',
        message: '<p>Tem certeza que deseja sair do aplicativo?</p>',
        confirmText: 'Sair',
        closeText: 'Cancelar',
      },
      width: '400px',
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (!confirmed) {
        return;
      }

      this.#loginService.logout().subscribe(() => {
          this.#app.clearSession();
          setTimeout(() => {
            this.#router.navigate(['/auth/login']);
          }, 200);
        });
    });
  }

  ngOnInit(): void {
    const date = this.#route.snapshot.queryParams['date'];
    this.loadMeals(date);
  }

  loadMeals(day?: string): void {
    this.mealStore.setLoading(true);

    this.#userMealService.list(day).subscribe({
      next: meals => {
        this.mealStore.setMeals(meals);
      },
      error: () => {
        this.mealStore.setError('Erro ao carregar refeições');
        this.#snackbar.open('Erro ao carregar refeições. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.loadMeals(day));
      }
    });
  }

  openFoodDialog(food?: Food, mealId?: number, mealType?: MealType): void {
    this.dialog.open(UserMealFormComponent, {
      data: food && mealType ? { food, mealId, mealType } : null
    });
  }


  onDateChange(date: string): void {
    this.#router.navigate([], {
      relativeTo: this.#route,
      queryParams: { date },
      queryParamsHandling: 'merge'
    });
    this.loadMeals(date);
  }

  confirmDeleteFood(mealId: number, foodId: number, foodName: string): void {
    const dialogRef = this.dialog.open(ConfirmationDialogComponent, {
      data: {
        title: 'Excluir alimento',
        message: `<p>Tem certeza que deseja excluir "<span class="font-weight-bold">${foodName}</span>"?</p>
        <p class="font-weight-bold">Esta ação não pode ser desfeita.</p>`,
        confirmText: 'Excluir',
        closeText: 'Cancelar'
      },
      width: '400px'
    });

    dialogRef.afterClosed().subscribe(confirmed => {
      if (confirmed) {
        this.deleteFood(mealId, foodId);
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

  openReplaceDialog(food: Food, mealId: number, mealType: MealType): void {
    const dialogRef = this.dialog.open(FoodReplaceDialogComponent, {
      data: { foodName: food.name },
      width: '400px'
    });

    dialogRef.afterClosed().subscribe(result => {
      if (!result) return;

      const snackRef: MatSnackBarRef<TextOnlySnackBar> = this.#snackbar.open('Gerando substituições com IA...', undefined, { duration: 0 });

      this.#aiService.replaceFood(food, result.reason).subscribe({
        next: response => {
          snackRef.dismiss();
          this.openReplaceResultDialog(response, mealId, mealType, food.id!);
        },
        error: () => {
          snackRef.dismiss();
          this.#snackbar.open('Erro ao gerar substituições. Tente novamente mais tarde.');
        }
      });
    });
  }

  private openReplaceResultDialog(response: { substitutions: FoodReplacement[]; explanation: string }, mealId: number, mealType: MealType, foodId: number): void {
    const dialogRef = this.dialog.open(FoodReplaceResultDialogComponent, {
      data: response,
      width: '450px'
    });

    dialogRef.afterClosed().subscribe((selected: FoodReplacement | null) => {
      if (!selected) return;

      const replacementFood: Food = {
        id: foodId,
        name: selected.name,
        weight: selected.weight,
        calories: selected.calories,
        protein: selected.protein,
        carbs: selected.carbs,
        fats: selected.fats,
        quantity: 1
      };

      this.openFoodDialog(replacementFood, mealId, mealType);
    });
  }

}
