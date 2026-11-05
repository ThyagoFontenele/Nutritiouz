import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { Nutritionist } from './nutritionist';
import { PatientNotifications } from './patient-notifications';
import { environment } from '../../environments/environment';
import { User } from '../user/user';
import { UserMeal } from '../user/user-meal';
import { DayTotals } from '../user/user-dashboard/day-totals';
import { WeightHistory } from '../user/weight-history';
import { Food } from '../shared/food';
import { FoodSubstitutesResponse } from '../shared/food-substitution';
import { NutritionGoals } from '../shared/nutrition-goals';
import { MealNote } from '../shared/meal-note';
import { MealType } from '../shared/meal-type';
import { AiFeedback, AiFeedbackPayload, AiHistoryEntry } from '../shared/ai-history.model';
import {
  Consultation,
  ConsultationListItem,
  ConsultationSummaryCard,
  ConsultationUpsertPayload,
} from './consultation/consultation.model';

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

  /**
   * Cria a conta do paciente já vinculada ao nutricionista logado. Mesmo payload
   * de `UserService.register`, sem a etapa de convite: quem cadastra a conta é
   * quem vai acompanhá-la.
   */
  createPatient(patient: User): Observable<User> {
    return this.#httpClient.post<User>(`${environment.apiBaseUrl}/nutritionist/patients`, patient);
  }

  removePatient(id: number): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/nutritionist/patients/${id}`);
  }

  /**
   * Refeições que o paciente registrou num dia (somente leitura), espelhando
   * `UserMealService.list`. Sem `day` o backend assume o dia atual.
   */
  listPatientMeals(patientId: number, day?: string): Observable<UserMeal[]> {
    return this.#httpClient.get<UserMeal[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/meals`,
      { params: new HttpParams({ fromObject: day ? { day } : {} }) });
  }

  /**
   * Totais diários de calorias e macros do paciente no período, espelhando
   * `UserMealService.getRange`, para a tela "Consumo calórico".
   */
  getPatientMealRange(patientId: number, from: string, to: string): Observable<DayTotals[]> {
    return this.#httpClient.get<DayTotals[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/meals/range`,
      { params: new HttpParams({ fromObject: { from, to } }) });
  }

  /** Histórico de peso do paciente (somente leitura), espelhando `UserService.getWeightHistory`. */
  getPatientWeightHistory(patientId: number): Observable<WeightHistory> {
    return this.#httpClient.get<WeightHistory>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/weight-history`);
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

  /**
   * Liga alimentos do paciente como substituições de `foodId`, nos dois
   * sentidos. Devolve as substituições do alimento como ficaram gravadas.
   */
  addPatientFoodSubstitutes(patientId: number, foodId: number, foodIds: number[]): Observable<FoodSubstitutesResponse> {
    return this.#httpClient.post<FoodSubstitutesResponse>(
      `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods/${foodId}/substitutes`, { foodIds });
  }

  /** Desfaz a ligação entre dois alimentos do paciente, nos dois sentidos. */
  removePatientFoodSubstitute(patientId: number, foodId: number, substituteId: number): Observable<void> {
    return this.#httpClient.delete<void>(
      `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/foods/${foodId}/substitutes/${substituteId}`);
  }

  getPatientGoals(patientId: number): Observable<NutritionGoals> {
    return this.#httpClient.get<NutritionGoals>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/goals`);
  }

  /**
   * Substitui todos os limites do paciente: o objeto vai sempre completo, então
   * campo nulo ou refeição ausente remove aquele limite. Sem `dailyCalories`,
   * que o backend calcula a partir das refeições e devolve na resposta.
   */
  savePatientGoals(patientId: number, goals: Omit<NutritionGoals, 'dailyCalories'>): Observable<NutritionGoals> {
    return this.#httpClient.put<NutritionGoals>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/goals`, goals);
  }

  listPatientMealNotes(patientId: number): Observable<MealNote[]> {
    return this.#httpClient.get<MealNote[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/meal-notes`);
  }

  /**
   * Grava a anotação de uma refeição; texto vazio a remove. O backend tira os
   * espaços das pontas e devolve o texto como ficou gravado.
   */
  savePatientMealNote(patientId: number, mealType: MealType, notes: string): Observable<MealNote> {
    return this.#httpClient.put<MealNote>(
      `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/meal-notes/${mealType}`, { notes });
  }

  listPatientAiHistory(patientId: number): Observable<AiHistoryEntry[]> {
    return this.#httpClient.get<AiHistoryEntry[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/ai-history`);
  }

  /** Marca o histórico de IA como visto até agora: tira o badge da aba e da listagem. */
  markAiHistorySeen(patientId: number): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/ai-history/seen`, {});
  }

  /** Só os pacientes com alguma novidade. */
  listNotifications(): Observable<PatientNotifications[]> {
    return this.#httpClient.get<PatientNotifications[]>(`${environment.apiBaseUrl}/nutritionist/notifications`);
  }

  getPatientNotifications(patientId: number): Observable<PatientNotifications> {
    return this.#httpClient.get<PatientNotifications>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/notifications`);
  }

  /**
   * SSE do nutricionista: um evento sempre que algum paciente usa a IA ou mexe
   * no chat. Abrir com `chatStream` (shared/chat/chat-stream.ts).
   */
  readonly notificationsStreamUrl = `${environment.apiBaseUrl}/nutritionist/stream`;

  /**
   * PUT, e não POST: o resultado é sempre exatamente um feedback por interação,
   * então reenviar atualiza em vez de criar um segundo. Resposta nula significa
   * que o feedback deixou de existir (sem avaliação e sem comentário).
   */
  saveAiFeedback(patientId: number, historyId: number, payload: AiFeedbackPayload): Observable<AiFeedback | null> {
    return this.#httpClient.put<AiFeedback | null>(
      `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/ai-history/${historyId}/feedback`, payload);
  }

  deleteAiFeedback(patientId: number, historyId: number): Observable<void> {
    return this.#httpClient.delete<void>(
      `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/ai-history/${historyId}/feedback`);
  }

  listConsultations(patientId: number): Observable<ConsultationListItem[]> {
    return this.#httpClient.get<ConsultationListItem[]>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations`);
  }

  getConsultation(patientId: number, consultationId: number): Observable<Consultation> {
    return this.#httpClient.get<Consultation>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations/${consultationId}`);
  }

  createConsultation(patientId: number, payload: ConsultationUpsertPayload): Observable<Consultation> {
    return this.#httpClient.post<Consultation>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations`, payload);
  }

  updateConsultation(patientId: number, consultationId: number, payload: ConsultationUpsertPayload): Observable<Consultation> {
    return this.#httpClient.put<Consultation>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations/${consultationId}`, payload);
  }

  finalizeConsultation(patientId: number, consultationId: number, payload: ConsultationUpsertPayload): Observable<Consultation> {
    return this.#httpClient.post<Consultation>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations/${consultationId}/finalize`, payload);
  }

  getLatestConsultationSummary(patientId: number): Observable<ConsultationSummaryCard> {
    return this.#httpClient.get<ConsultationSummaryCard>(`${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultation-summary`);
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

  /** Nutricionista do usuário logado, ou `null` se ele não tiver nenhum. */
  getMyNutritionist(): Observable<Nutritionist | null> {
    return this.#httpClient.get<Nutritionist | null>(`${environment.apiBaseUrl}/user/nutritionist`);
  }

  unlinkNutritionist(): Observable<void> {
    return this.#httpClient.delete<void>(`${environment.apiBaseUrl}/user/nutritionist`);
  }
}
