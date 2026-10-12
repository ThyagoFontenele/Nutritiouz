import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { NutritionGoals } from '../shared/nutrition-goals';

@Injectable({
  providedIn: 'root',
})
export class UserGoalsService {
  readonly #httpClient = inject(HttpClient);

  /** Metas que o nutricionista definiu para o paciente logado. */
  getMyGoals(): Observable<NutritionGoals> {
    return this.#httpClient.get<NutritionGoals>(`${environment.apiBaseUrl}/user/goals`);
  }
}
