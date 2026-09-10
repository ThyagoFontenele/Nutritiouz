export enum MealType {
  Breakfast = 1,
  Lunch,
  Snack,
  Dinner,
}

/** Opções na ordem canônica das refeições, para selects e chips. */
export const MEAL_TYPE_OPTIONS: readonly { value: MealType; label: string }[] = [
  { value: MealType.Breakfast, label: 'Café da manhã' },
  { value: MealType.Lunch, label: 'Almoço' },
  { value: MealType.Snack, label: 'Lanche' },
  { value: MealType.Dinner, label: 'Jantar' },
];

/** Rótulo pt-BR de um tipo de refeição. */
export function mealTypeLabel(type: MealType): string {
  return MEAL_TYPE_OPTIONS.find(option => option.value === type)?.label ?? '';
}
