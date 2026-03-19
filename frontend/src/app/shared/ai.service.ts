import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { Food } from './food';

export interface FoodReplacement {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  reason: string;
}

export interface FoodReplaceResponse {
  substitutions: FoodReplacement[];
  explanation: string;
}

export interface FoodSuggestion {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  reason: string;
}

export interface FoodSuggestResponse {
  suggestion: FoodSuggestion;
  explanation: string;
}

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

  replaceFood(food: Food, reason?: string): Observable<FoodReplaceResponse> {
    return this.#httpClient.post<FoodReplaceResponse>(`${environment.apiBaseUrl}/ai/food/replace`, {
      food: {
        name: food.name,
        weight: food.weight,
        calories: food.calories,
        protein: food.protein,
        carbs: food.carbs,
        fats: food.fats,
      },
      reason: reason ?? ''
    });
  }

  suggestFood(foods: string[]): Observable<FoodSuggestResponse> {
    return this.#httpClient.post<FoodSuggestResponse>(`${environment.apiBaseUrl}/ai/food/suggestion`, {
      foods
    });
  }
}
