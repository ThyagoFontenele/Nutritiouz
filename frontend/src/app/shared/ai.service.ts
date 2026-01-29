import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { Food } from './food';


@Injectable({
  providedIn: 'root'
})
export class AiService {
  readonly #httpClient = inject(HttpClient);

  fetchNutrients(foodName: string, weight: number): Observable<Food> {

    return this.#httpClient.post<Food>(`${environment.apiBaseUrl}/ai/food/macro`,
      { foodName, weight }
    );
  }
}
