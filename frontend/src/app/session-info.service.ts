import { HttpClient } from '@angular/common/http';
import { Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { BaseApiUrl } from '../variables';
import { SessionInfo } from './session-info.model';

@Injectable({
  providedIn: 'root',
})
export class SessionInfoService {
  constructor(private readonly httpClient: HttpClient) {

  }

  get(): Observable<SessionInfo> {
    return this.httpClient.get<SessionInfo>(`${BaseApiUrl}/sessionInfo`);
  }
}
