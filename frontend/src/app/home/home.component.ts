import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatFabButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';

import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { CustomSpinnerComponent } from '../shared/custom-spinner/custom-spinner.component';
import { UserMealService } from '../shared/user/user-meal.service';
import { UserMeal } from '../shared/user/user-meal';
import { RouterLink } from '@angular/router';
import { SnackbarService } from '../shared/snackbar.service';
import { MatAccordion, MatExpansionModule } from '@angular/material/expansion';
import { MealType } from '../shared/user/meal-type';
import { MatBadgeModule } from '@angular/material/badge';

@Component({
  selector: 'app-home',
  imports: [
    CommonModule,
    NutritiouzToolbarComponent,
    MatFabButton,
    MatIcon,
    CustomSpinnerComponent,
    MatCardModule,
    RouterLink,
    MatExpansionModule,
    MatAccordion,
    MatBadgeModule,
  ],
  templateUrl: './home.component.html',
  styleUrl: './home.component.scss',
})
export class HomeComponent implements OnInit {
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);

  meals: UserMeal[] = [];
  totalCalories = 0;
  dailyTarget = 2350;

  ngOnInit(): void {
    this.loadMeals();
  }

  loadMeals(): void {
    this.#userMealService.list().subscribe({
      next: meals => {
        this.meals = meals;

        for (const meal of this.meals) {
          meal.label = this.formatMealLabel(meal.type);

          let calories = 0;
          for (const food of meal.foods) {
            calories += food.calories * (food.quantity ?? 1);
          }

          this.totalCalories += calories;
          meal.calories = calories;
        }
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar refeições. Tente novamente mais tarde.', 'Tentar novamente')
        .onAction()
        .subscribe(() => {this.loadMeals()});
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
