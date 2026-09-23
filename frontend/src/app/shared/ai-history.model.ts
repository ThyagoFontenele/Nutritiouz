export enum AiHistoryType {
  FoodSuggestion = 1,
  FoodReplace = 2,
  FoodCalorieEquiv = 3,
  FoodPhoto = 4,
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

/** A foto não é guardada; o request só marca a origem. */
export interface FoodPhotoRequest {
  source: 'photo';
}

export type AiHistoryRequest = SuggestionRequest | ReplaceRequest | CalorieEquivRequest | FoodPhotoRequest;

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

/** Resposta que decide se a toolbar do paciente mostra o ícone e o badge. */
export interface AiFeedbackUnread {
  hasNutritionist: boolean;
  unreadCount: number;
}

export const AI_FEEDBACK_MAX_COMMENT_LENGTH = 1000;
