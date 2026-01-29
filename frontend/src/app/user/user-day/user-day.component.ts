import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { CustomSpinnerComponent } from '../../shared/custom-spinner/custom-spinner.component';
import { UserMealService } from '../user-meal.service';
import { RouterLink } from '@angular/router';
import { SnackbarService } from '../../shared/snackbar.service';
import { MatAccordion, MatExpansionModule } from '@angular/material/expansion';
import { MealType } from '../../shared/meal-type';
import { MatBadgeModule } from '@angular/material/badge';
import { MatDialog } from '@angular/material/dialog';
import { UserMealFormComponent } from '../user-meal-form/user-meal-form.component';
import { UserMealStore } from '../../shared/user-meal.store';
import { AppContext } from '../../app-context';
import { SelectDayChipComponent } from '../../shared/select-day-chip/select-day-chip.component';

@Component({
  selector: 'app-user-day',
  imports: [
    CommonModule,
    NutritiouzToolbarComponent,
    MatIcon,
    CustomSpinnerComponent,
    MatCardModule,
    RouterLink,
    MatExpansionModule,
    MatAccordion,
    MatBadgeModule,
    MatButton,
    SelectDayChipComponent
  ],
  templateUrl: './user-day.component.html',
  styleUrl: './user-day.component.scss',
})
export class UserDayComponent implements OnInit {
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly mealStore = inject(UserMealStore);
  readonly #app = inject(AppContext);
  readonly dialog = inject(MatDialog);

  dailyTarget = this.#app.user?.caloriesTarget;

  ngOnInit(): void {
    this.loadMeals();
  }

  loadMeals(): void {
    this.mealStore.setLoading(true);

    this.#userMealService.list().subscribe({
      next: meals => {
        this.mealStore.setMeals(meals);
      },
      error: () => {
        this.mealStore.setError('Erro ao carregar refeições');
        this.#snackbar.open('Erro ao carregar refeições. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.loadMeals());
      }
    });
  }

  formatDate(date: Date): string {
    return new Date(date).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric'
    });
  }

  formatTime(date: Date): string {
    return new Date(date).toLocaleTimeString('pt-BR', {
      hour: '2-digit',
      minute: '2-digit'
    });
  }

  openFoodDialog(): void {
    this.dialog.open(UserMealFormComponent);
  }

  private formatMealLabel(type: MealType): string {
    switch (type) {
      case MealType.Breakfast:
        return 'Café da manhã';
      case MealType.Lunch:
        return 'Almoço';
      case MealType.Dinner:
        return 'Jantar';
      default:
        return 'Lanche';
    }
  }

}
