import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatFabButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';

import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { CustomSpinnerComponent } from '../shared/custom-spinner/custom-spinner.component';
import { UserMealService } from '../shared/user/user-meal.service';
import { UserMeal } from '../shared/user/user-meal';
import { RouterLink } from '@angular/router';
import { SnackbarService } from '../shared/snackbar.service';

@Component({
  selector: 'app-home',
  imports: [
    CommonModule,
    NutritiouzToolbarComponent,
    MatFabButton,
    MatIcon,
    CustomSpinnerComponent,
    MatCardModule,
    MatDividerModule,
    RouterLink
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
      next: (response: any) => {
        this.meals = response.data;

        for (const meal of this.meals) {
          for (const food of meal.food) {
            this.totalCalories += food.calories;
          }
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
}
