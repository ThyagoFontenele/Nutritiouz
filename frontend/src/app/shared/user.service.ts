import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { BaseApiUrl } from '../../env';
import { User } from './user.model';

@Injectable({
  providedIn: 'root',
})
export class UserService {

  constructor(private readonly httpClient: HttpClient) {

  }

  register(user: User): Observable<void> {
    return this.httpClient.post<void>(`${BaseApiUrl}/user`, user);
  }
}
