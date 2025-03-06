import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { BaseApiUrl } from '../../variables';
import { Login } from './login.model';

@Injectable({
  providedIn: 'root',
})
export class LoginService {

  constructor(private readonly httpClient: HttpClient) {

  }

  signIn(login: Login): Observable<void> {
    return this.httpClient.post<void>(`${BaseApiUrl}/auth/signIn`, login);
  }
}
