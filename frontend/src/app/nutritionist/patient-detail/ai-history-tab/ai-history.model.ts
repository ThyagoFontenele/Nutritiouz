export enum AiHistoryType {
  FoodSuggestion = 1,
  FoodReplace = 2,
  FoodCalorieEquiv = 3,
}

export interface AiHistoryFoodItem {
  name: string;
  weight?: number;
  calories?: number;
  protein?: number;
  carbs?: number;
  fats?: number;
  reason?: string;
}

/** Per-type request shapes, mirroring what each AI handler stores in `input`. */
export interface SuggestionRequest {
  foods: string[];
}

export interface ReplaceRequest {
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

export interface CalorieEquivRequest {
  source_food: {
    name: string;
    weight_g?: number;
    calories?: number;
  };
  target_food: string;
}

export type AiHistoryRequest = SuggestionRequest | ReplaceRequest | CalorieEquivRequest;

export interface AiHistoryEntry {
  id: number;
  type: AiHistoryType;
  createdAt: string;
  explanation: string;
  items: AiHistoryFoodItem[];
  request: AiHistoryRequest;
}
