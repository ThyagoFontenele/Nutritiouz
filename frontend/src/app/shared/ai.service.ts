import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { Food } from './food';

export interface FoodReplaceRequest {
  food: {
    name: string;
    weight?: number;
    calories?: number;
    protein?: number;
    carbs?: number;
    fats?: number;
  };
  reason?: string;
}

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

export interface FoodCalorieEquivRequest {
  source_food: {
    name: string;
    weight_g: number;
    calories: number;
  };
  target_food: string;
}

export interface FoodCalorieEquivResponse {
  result: {
    name: string;
    weight: number;
    calories: number;
    protein: number;
    carbs: number;
    fats: number;
    reason: string;
  };
  explanation: string;
}

/** Um alimento identificado na foto, no mesmo formato de um alimento. */
export interface FoodPhotoFood {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
}

/** Cada alimento do prato separado, mais o resumo do que a IA identificou. */
export interface FoodPhotoResponse {
  foods: FoodPhotoFood[];
  explanation: string;
}

/** O que a IA entendeu do áudio e cada alimento falado. */
export interface FoodVoiceResponse {
  transcription: string;
  foods: FoodPhotoFood[];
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

  suggestFood(foods: string[]): Observable<FoodSuggestResponse> {
    return this.#httpClient.post<FoodSuggestResponse>(`${environment.apiBaseUrl}/ai/food/suggestion`, {
      foods
    });
  }

  replaceFood(req: FoodReplaceRequest): Observable<FoodReplaceResponse> {
    return this.#httpClient.post<FoodReplaceResponse>(`${environment.apiBaseUrl}/ai/food/replace`, req);
  }

  calorieEquiv(req: FoodCalorieEquivRequest): Observable<FoodCalorieEquivResponse> {
    return this.#httpClient.post<FoodCalorieEquivResponse>(`${environment.apiBaseUrl}/ai/food/swap`, req);
  }

  analyzeFoodPhoto(image: Blob): Observable<FoodPhotoResponse> {
    const body = new FormData();
    body.append('image', image, 'foto.jpg');
    return this.#httpClient.post<FoodPhotoResponse>(`${environment.apiBaseUrl}/ai/food/photo`, body);
  }

  /** filename precisa da extensão do formato gravado (.webm, .mp4...). */
  analyzeFoodVoice(audio: Blob, filename: string): Observable<FoodVoiceResponse> {
    const body = new FormData();
    body.append('audio', audio, filename);
    return this.#httpClient.post<FoodVoiceResponse>(`${environment.apiBaseUrl}/ai/food/voice`, body);
  }
}
