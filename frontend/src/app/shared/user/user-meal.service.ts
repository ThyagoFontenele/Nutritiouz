import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { UserMeal } from './user-meal';
import { AddFoodToMeal } from './add-food-to-meal';

@Injectable({
  providedIn: 'root',
})
export class UserMealService {
  readonly #httpClient = inject(HttpClient);

  list(day?: string): Observable<UserMeal[]> {
    return this.#httpClient.get<UserMeal[]>(`${environment.apiBaseUrl}/meal`,
      { params: new HttpParams({ fromObject: day ? { day } : {} }) });
  }

  addFood(request: AddFoodToMeal): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/meal/food`, request);
  }

  removeFood(mealId: number, foodId: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal/food?mealId=${mealId}&foodId=${foodId}`);
  }

  delete(id: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/meal?id=${id}`);
  }
}
