import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { User } from './user';
import { environment } from '../../../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class UserService {
  readonly #httpClient = inject(HttpClient);

  register(user: User): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/user`, user);
  }
}
