import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { UserFood } from './user-food';

@Injectable({
  providedIn: 'root',
})
export class UserFoodService {
  constructor(private readonly httpClient: HttpClient) {}

  list(): Observable<{ data: UserFood[] }> {
    return this.httpClient.get<{ data: UserFood[] }>(`${environment.apiBaseUrl}/foods`);
  }

  create(userFood: UserFood): Observable<void> {
    return this.httpClient.post<void>(`${environment.apiBaseUrl}/food`, userFood);
  }

  update(userFood: UserFood): Observable<void> {
    return this.httpClient.put<void>(`${environment.apiBaseUrl}/food`, userFood);
  }

  delete(id: number): Observable<void> {
    return this.httpClient.delete<void>(`${environment.apiBaseUrl}/food?id=${id}`);
  }
}