import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatFabButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';
import { MatDividerModule } from '@angular/material/divider';

import { NutritiouzToolbarComponent } from '../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { CustomSpinnerComponent } from '../shared/custom-spinner/custom-spinner.component';
import { UserFoodService } from '../shared/user-food.service';
import { UserFood } from '../shared/user-food';
import { RouterLink } from '@angular/router';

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
  readonly #userFoodService = inject(UserFoodService);

  meals: UserFood[] = [];
  totalCalories = 0;
  dailyTarget = 2350;

  ngOnInit(): void {
    this.loadMeals();
  }

  loadMeals(): void {
    this.#userFoodService.list().subscribe({
      next: (response: any) => {
        this.meals = response.data.sort((a: UserFood, b: UserFood) => 
          new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
        );
        this.totalCalories = this.meals.reduce((sum, meal) => sum + meal.calories, 0);
      },
      error: (err) => {
        console.error('Erro ao carregar refeições', err);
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
