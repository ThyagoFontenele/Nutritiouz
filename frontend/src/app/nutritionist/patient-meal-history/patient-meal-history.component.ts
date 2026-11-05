import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { MatAccordion, MatExpansionModule } from '@angular/material/expansion';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { DatapickerChipComponent } from '../../shared/datapicker-chip/datapicker-chip.component';
import { CustomSpinnerComponent } from '../../shared/custom-spinner/custom-spinner.component';
import { NutrientItemComponent } from '../../shared/nutrient-item/nutrient-item.component';
import { FoodCardComponent } from '../../shared/food-card/food-card.component';
import { UserMealStore } from '../../shared/user-meal.store';
import { MealType } from '../../shared/meal-type';
import { AppContext } from '../../app-context';
import { NutritionistService } from '../nutritionist.service';
import { SnackbarService } from '../../shared/snackbar.service';

/**
 * Histórico de refeições de um paciente para o nutricionista — reaproveita a UI
 * da tela `user-day` (calendário, anel de calorias, macros, acordeão e cards),
 * porém somente leitura: sem IA, sem registrar/editar/excluir alimentos.
 */
@Component({
  selector: 'app-patient-meal-history',
  imports: [
    CommonModule,
    RouterLink,
    MatButtonModule,
    MatIconModule,
    MatProgressSpinnerModule,
    MatExpansionModule,
    MatAccordion,
    NutritiouzToolbarComponent,
    DatapickerChipComponent,
    CustomSpinnerComponent,
    NutrientItemComponent,
    FoodCardComponent,
  ],
  // Instância própria do store: isola o histórico do paciente do estado da tela
  // do usuário logado (o store é providedIn: 'root'). Os `app-food-card` filhos
  // resolvem esta mesma instância — inofensivo, pois vão read-only.
  providers: [UserMealStore],
  templateUrl: './patient-meal-history.component.html',
  styleUrl: './patient-meal-history.component.scss',
})
export class PatientMealHistoryComponent implements OnInit {
  readonly mealStore = inject(UserMealStore);
  readonly #route = inject(ActivatedRoute);
  readonly #app = inject(AppContext);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  readonly #patientId = Number(this.#route.snapshot.paramMap.get('id'));
  /** Exposto para o link "Consumo calórico" da toolbar. */
  readonly patientId = this.#patientId;

  readonly patientName = signal<string>('');
  readonly selectedDate = signal<string>(this.#app.today.toISOString().split('T')[0]);
  // Alvo do anel de calorias — vem do paciente (na tela original é o do usuário
  // logado, via AppContext.user). A meta do nutricionista vence a estimativa.
  readonly #caloriesBurned = signal(0);
  readonly #dailyCaloriesGoal = signal<number | null>(null);
  readonly dailyBurned = computed(() => this.#dailyCaloriesGoal() ?? this.#caloriesBurned());

  ngOnInit(): void {
    this.#nutritionistService.getPatient(this.#patientId).subscribe({
      next: patient => {
        this.patientName.set(patient.name ?? '');
        this.#caloriesBurned.set(patient.caloriesBurned ?? 0);
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar dados do paciente.');
      },
    });

    this.#nutritionistService.getPatientGoals(this.#patientId).subscribe({
      next: goals => this.#dailyCaloriesGoal.set(goals.dailyCalories),
    });

    this.loadMeals(this.selectedDate());
  }

  onDateChange(date: string): void {
    this.selectedDate.set(date);
    this.loadMeals(date);
  }

  loadMeals(day?: string): void {
    this.mealStore.setLoading(true);

    this.#nutritionistService.listPatientMeals(this.#patientId, day).subscribe({
      next: meals => {
        this.mealStore.setMeals(meals);
      },
      error: () => {
        this.mealStore.setError('Erro ao carregar refeições');
        this.#snackbar.open('Erro ao carregar refeições. Tente novamente mais tarde.', 'Tentar novamente')
          .onAction()
          .subscribe(() => this.loadMeals(day));
      },
    });
  }

  getMealIcon(type: MealType): string {
    switch (type) {
      case MealType.Breakfast:
        return 'coffee';
      case MealType.Lunch:
        return 'meal_lunch';
      case MealType.Dinner:
        return 'meal_dinner';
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
}
