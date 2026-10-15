import { MealType } from './meal-type';

/** Mesmo limite do backend (schemas.MealNoteMaxLength). */
export const MEAL_NOTE_MAX_LENGTH = 2000;

/**
 * Anotação do nutricionista sobre como o paciente deve montar uma refeição,
 * texto livre (ex.: "100g de proteína; 60g de arroz ou macarrão"). No máximo
 * uma por refeição; refeição ausente na lista = sem anotação.
 */
export interface MealNote {
  mealType: MealType;
  notes: string;
}

/** Texto da anotação de uma refeição, ou `null` quando não há. */
export function mealNoteText(notes: readonly MealNote[], type: MealType): string | null {
  return notes.find(note => note.mealType === type)?.notes || null;
}

/**
 * Copia a lista trocando a anotação de uma refeição. Texto vazio remove a
 * anotação. Mantém a ordem do tipo, como o backend devolve.
 */
export function withMealNote(notes: readonly MealNote[], type: MealType, text: string): MealNote[] {
  const updated = notes.filter(note => note.mealType !== type);
  if (text) {
    updated.push({ mealType: type, notes: text });
  }
  return updated.sort((a, b) => a.mealType - b.mealType);
}
