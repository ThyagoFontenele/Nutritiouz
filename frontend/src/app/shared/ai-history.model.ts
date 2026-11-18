import { MealType } from './meal-type';

export enum AiHistoryType {
  FoodSuggestion = 1,
  FoodReplace = 2,
  FoodCalorieEquiv = 3,
  /** Registro de refeição por foto. Só entra no histórico quando o paciente salva. */
  FoodPhoto = 4,
  /** Registro de refeição por descrição (digitada ou ditada). Idem. */
  FoodText = 5,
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

/** Alimento como o paciente salvou depois de revisar a análise. */
export interface FoodBatchRegisteredItem {
  name: string;
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
  quantity: number;
}

/**
 * Registro por foto ou por descrição. A foto não é guardada, então só a
 * descrição tem texto. mealType, day e registered dizem onde e o que o
 * paciente salvou; a resposta da IA (items) é a estimativa original.
 */
export interface FoodBatchRequest {
  text?: string;
  mealType: MealType;
  /** Formato YYYY-MM-DD. */
  day: string;
  registered: FoodBatchRegisteredItem[];
}

export type AiHistoryRequest = SuggestionRequest | ReplaceRequest | CalorieEquivRequest | FoodBatchRequest;

export enum AiFeedbackRating {
  Like = 1,
  Dislike = 2,
}

/**
 * O que o nutricionista avaliou numa interação. `rating` nulo com `comment`
 * preenchido é válido — é feedback só de comentário. Os dois vazios ao mesmo
 * tempo não existem: o backend apaga o registro nesse caso.
 */
export interface AiFeedback {
  rating: AiFeedbackRating | null;
  comment: string;
  updatedAt: string;
}

export interface AiHistoryEntry {
  id: number;
  type: AiHistoryType;
  createdAt: string;
  explanation: string;
  items: AiHistoryFoodItem[];
  request: AiHistoryRequest;
  /** Ausente quando o nutricionista ainda não avaliou a interação. */
  feedback?: AiFeedback;
  /**
   * Índice em `items` da substituição que o paciente clicou. Só existe em
   * substituições e quando ele escolheu alguma.
   */
  chosenItemIndex?: number;
  /**
   * Só vem na listagem do próprio paciente. O nutricionista não recebe este
   * campo — ele não fica sabendo se o paciente leu.
   */
  unread?: boolean;
}

/** Payload do PUT de feedback. Os dois campos vazios removem o feedback. */
export interface AiFeedbackPayload {
  rating: AiFeedbackRating | null;
  comment: string;
}

export const AI_FEEDBACK_MAX_COMMENT_LENGTH = 1000;
