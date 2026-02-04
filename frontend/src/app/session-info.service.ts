import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { SessionInfo } from './session-info.model';
import { environment } from '../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class SessionInfoService {
  readonly #httpClient = inject(HttpClient);

  get(): Observable<SessionInfo> {
    return this.#httpClient.get<SessionInfo>(`${environment.apiBaseUrl}/sessionInfo`);
  }
}
