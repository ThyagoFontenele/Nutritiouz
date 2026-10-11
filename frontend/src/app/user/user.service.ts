import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { User } from './user';
import { WeightHistory, WeightUpdate } from './weight-history';
import { environment } from '../../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class UserService {
  readonly #httpClient = inject(HttpClient);

  register(user: User): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/user`, user);
  }

  update(user: User): Observable<User> {
    return this.#httpClient.put<User>(`${environment.apiBaseUrl}/user`, user);
  }

  getWeightHistory(): Observable<WeightHistory> {
    return this.#httpClient.get<WeightHistory>(`${environment.apiBaseUrl}/user/weight-history`);
  }

  updateWeight(update: WeightUpdate): Observable<User> {
    return this.#httpClient.put<User>(`${environment.apiBaseUrl}/user/weight`, update);
  }
}
