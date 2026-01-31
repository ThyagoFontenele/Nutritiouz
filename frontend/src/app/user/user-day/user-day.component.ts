import { Component, OnInit, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MatButton } from '@angular/material/button';
import { MatIcon } from '@angular/material/icon';
import { MatCardModule } from '@angular/material/card';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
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

@Component({
  selector: 'app-user-day',
  imports: [
    CommonModule,
    NutritiouzToolbarComponent,
    MatIcon,
    CustomSpinnerComponent,
    MatCardModule,
    MatExpansionModule,
    MatAccordion,
    MatBadgeModule,
    MatButton,
    MatProgressSpinnerModule,
    DatapickerChipComponent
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
  readonly #route = inject(ActivatedRoute);
  readonly #router = inject(Router);

  dailyTarget = this.#app.user?.caloriesTarget;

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

  openFoodDialog(): void {
    this.dialog.open(UserMealFormComponent);
  }

  onDateChange(date: string): void {
    this.#router.navigate([], {
      relativeTo: this.#route,
      queryParams: { date },
      queryParamsHandling: 'merge'
    });
    this.loadMeals(date);
  }

}
