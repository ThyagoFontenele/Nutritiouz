import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { Login } from './login.model';
import { environment } from '../../environments/environment';
import { User } from '../user/user';
import { Nutritionist } from '../nutritionist/nutritionist';

@Injectable({
  providedIn: 'root',
})
export class LoginService {
  readonly #httpClient = inject(HttpClient);

  signIn(login: Login): Observable<User> {
    return this.#httpClient.post<User>(`${environment.apiBaseUrl}/auth/signIn`, login);
  }

  nutritionistSignIn(login: Login): Observable<Nutritionist> {
    return this.#httpClient.post<Nutritionist>(`${environment.apiBaseUrl}/auth/nutritionist/signIn`, login);
  }

  logout(): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/auth/logout`, {});
  }
}
