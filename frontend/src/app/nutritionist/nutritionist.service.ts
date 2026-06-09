import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { Nutritionist } from './nutritionist';
import { environment } from '../../environments/environment';
import { User } from '../user/user';
import { Food } from '../shared/food';
import { AiHistoryEntry } from './patient-detail/ai-history-tab/ai-history.model';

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

  getPatient(id: number): Observable<User> {
    return this.#httpClient.get<User>(`${environment.apiBaseUrl}/nutritionist/patients/${id}`);
  }

  listPatientFoods(patientId: number): Observable<Food[]> {
    return this.#httpClient.get<Food[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods`);
  }

  createPatientFood(patientId: number, food: Omit<Food, 'id' | 'quantity'>): Observable<Food> {
    return this.#httpClient.post<Food>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods`, food);
  }

  updatePatientFood(patientId: number, foodId: number, food: Omit<Food, 'id' | 'quantity'>): Observable<Food> {
    return this.#httpClient.put<Food>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods/${foodId}`, food);
  }

  deletePatientFood(patientId: number, foodId: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods/${foodId}`);
  }

  listPatientAiHistory(patientId: number): Observable<AiHistoryEntry[]> {
    return this.#httpClient.get<AiHistoryEntry[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/ai-history`);
  }

  searchNutritionistFoods(query: string): Observable<Food[]> {
    return this.#httpClient.get<Food[]>(`${environment.apiBaseUrl}/nutritionist/foods/search`,
      { params: new HttpParams({ fromObject: { q: query } }) });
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
