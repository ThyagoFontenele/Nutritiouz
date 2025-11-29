import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { SessionInfo } from './session-info.model';
import { environment } from '../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class SessionInfoService {
  constructor(private readonly httpClient: HttpClient) {

  }

  get(): Observable<SessionInfo> {
    return this.httpClient.get<SessionInfo>(`${environment.apiBaseUrl}/sessionInfo`);
  }
}
