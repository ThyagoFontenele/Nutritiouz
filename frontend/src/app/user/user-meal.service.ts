import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { UserMeal } from './user-meal';
import { MealType } from '../shared/meal-type';
import { Food } from '../shared/food';
import { UserMealFood } from '../shared/user-meal-food';

@Injectable({
  providedIn: 'root',
})
export class UserMealService {
  readonly #httpClient = inject(HttpClient);

  list(date?: string): Observable<UserMeal[]> {
    return this.#httpClient.get<UserMeal[]>(`${environment.apiBaseUrl}/meal`,
      { params: new HttpParams({ fromObject: date ? { day: date } : {} }) });
  }

  saveFood(mealFood: UserMealFood): Observable<{mealType: MealType, food: Food}> {
    return this.#httpClient.post<{mealType: MealType, food: Food}>(`${environment.apiBaseUrl}/meal/food`, mealFood);
  }

  removeFood(mealId: number, foodId: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal/food?mealId=${mealId}&foodId=${foodId}`);
  }

  searchFood(query: string): Observable<Food[]> {
    return this.#httpClient.get<Food[]>(`${environment.apiBaseUrl}/food/search`,
      { params: new HttpParams({ fromObject: { q: query } }) });
  }

  delete(id: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal?id=${id}`);
  }
}
