import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { UserMeal } from './user-meal';

@Injectable({
  providedIn: 'root',
})
export class UserMealService {
  readonly #httpClient = inject(HttpClient);

  list(): Observable<{ data: UserMeal[] }> {
    return this.#httpClient.get<{ data: UserMeal[] }>(`${environment.apiBaseUrl}/foods`);
  }

  create(userFood: UserMeal): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/food`, userFood);
  }

  update(userFood: UserMeal): Observable<void> {
    return this.#httpClient.put<void>(`${environment.apiBaseUrl}/food`, userFood);
  }

  delete(id: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/food?id=${id}`);
  }
}
