import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { UserMeal } from './user-meal';
import { Food } from '../shared/food';
import { UserMealFood } from '../shared/user-meal-food';
import { MealFoodsBatchRequest, MealFoodsBatchResponse, NewMealFoodsBatchRequest } from '../shared/meal-foods-batch';
import { SubstituteMealFoodRequest, SubstituteMealFoodResponse } from '../shared/food-substitution';
import { DayTotals } from './user-dashboard/day-totals';

@Injectable({
  providedIn: 'root',
})
export class UserMealService {
  readonly #httpClient = inject(HttpClient);

  list(date?: string): Observable<UserMeal[]> {
    return this.#httpClient.get<UserMeal[]>(`${environment.apiBaseUrl}/meal`,
      { params: new HttpParams({ fromObject: date ? { day: date } : {} }) });
  }

  getRange(from: string, to: string): Observable<DayTotals[]> {
    return this.#httpClient.get<DayTotals[]>(`${environment.apiBaseUrl}/meal/range`,
      { params: new HttpParams({ fromObject: { from, to } }) });
  }

  saveFood(mealFood: UserMealFood): Observable<UserMealFood> {
    return this.#httpClient.post<UserMealFood>(`${environment.apiBaseUrl}/meal/food`, mealFood);
  }

  removeFood(mealId: number, foodId: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal/food?mealId=${mealId}&foodId=${foodId}`);
  }

  /** Catálogo completo de alimentos já cadastrados, para a seleção em lote. */
  listFoods(): Observable<Food[]> {
    return this.#httpClient.get<Food[]>(`${environment.apiBaseUrl}/food`);
  }

  saveFoodsBatch(payload: MealFoodsBatchRequest): Observable<MealFoodsBatchResponse> {
    return this.#httpClient.post<MealFoodsBatchResponse>(`${environment.apiBaseUrl}/meal/food/batch`, payload);
  }

  /** Registra alimentos que ainda não estão no catálogo, todos de uma vez. */
  saveNewFoodsBatch(payload: NewMealFoodsBatchRequest): Observable<MealFoodsBatchResponse> {
    return this.#httpClient.post<MealFoodsBatchResponse>(`${environment.apiBaseUrl}/meal/food/batch/new`, payload);
  }

  /** Troca um alimento da refeição por uma substituição definida pelo nutricionista. */
  substituteFood(request: SubstituteMealFoodRequest): Observable<SubstituteMealFoodResponse> {
    return this.#httpClient.post<SubstituteMealFoodResponse>(`${environment.apiBaseUrl}/meal/food/substitute`, request);
  }

  searchFood(query: string): Observable<Food[]> {
    return this.#httpClient.get<Food[]>(`${environment.apiBaseUrl}/food/search`,
      { params: new HttpParams({ fromObject: { q: query } }) });
  }

  delete(id: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal?id=${id}`);
  }
}
