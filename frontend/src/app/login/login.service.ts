import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { Login } from './login.model';
import { environment } from '../../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class LoginService {
  constructor(private readonly httpClient: HttpClient) {}

  signIn(login: Login): Observable<void> {
    return this.httpClient.post<void>(`${environment.apiBaseUrl}/auth/signIn`, login);
  }
}
