import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { NutritionGoals } from '../shared/nutrition-goals';
import { MealNote } from '../shared/meal-note';
import { FoodSubstitutes } from '../shared/food-substitution';

@Injectable({
  providedIn: 'root',
})
export class UserGoalsService {
  readonly #httpClient = inject(HttpClient);

  /** Metas que o nutricionista definiu para o paciente logado. */
  getMyGoals(): Observable<NutritionGoals> {
    return this.#httpClient.get<NutritionGoals>(`${environment.apiBaseUrl}/user/goals`);
  }

  /** Anotações do nutricionista sobre como montar cada refeição. */
  getMyMealNotes(): Observable<MealNote[]> {
    return this.#httpClient.get<MealNote[]>(`${environment.apiBaseUrl}/user/meal-notes`);
  }

  /** Alimentos que o nutricionista liberou para trocar por outros, por alimento. */
  getMyFoodSubstitutes(): Observable<FoodSubstitutes[]> {
    return this.#httpClient.get<FoodSubstitutes[]>(`${environment.apiBaseUrl}/user/food-substitutes`);
  }
}
