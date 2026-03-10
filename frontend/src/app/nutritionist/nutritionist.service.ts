import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { Nutritionist } from './nutritionist';
import { environment } from '../../environments/environment';
import { User } from '../user/user';

export interface PatientInviteResponse {
  id: number;
  nutritionistId: number;
  nutritionistName: string;
  status: number;
  createdAt: string;
}

@Injectable({
  providedIn: 'root',
})
export class NutritionistService {
  readonly #httpClient = inject(HttpClient);

  register(nutritionist: Nutritionist & { password: string }): Observable<Nutritionist> {
    return this.#httpClient.post<Nutritionist>(`${environment.apiBaseUrl}/nutritionist`, nutritionist);
  }

  listPatients(): Observable<User[]> {
    return this.#httpClient.get<User[]>(`${environment.apiBaseUrl}/nutritionist/patients`);
  }

  sendInvite(email: string): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/nutritionist/invite`, { email });
  }

  getPendingInvites(): Observable<PatientInviteResponse[]> {
    return this.#httpClient.get<PatientInviteResponse[]>(`${environment.apiBaseUrl}/user/invites`);
  }

  respondInvite(id: number, accept: boolean): Observable<void> {
    return this.#httpClient.put<void>(`${environment.apiBaseUrl}/user/invites/${id}`, { accept });
  }
}
