import { Food } from './food';

/**
 * Substituições de um alimento, como o paciente as recebe: os alimentos que o
 * nutricionista liberou para trocar por ele. A ligação é de mão dupla e vale só
 * para aquele paciente.
 */
export interface FoodSubstitutes {
  foodId: number;
  substitutes: Food[];
}

export interface SubstituteMealFoodRequest {
  mealId: number;
  foodId: number;
  substituteId: number;
}

export interface SubstituteMealFoodResponse {
  mealId: number;
  /** O alimento que saiu da refeição. */
  replacedFoodId: number;
  /** O substituto, com as porções que ficaram gravadas. */
  food: Food;
}

/** Resposta do POST de substituições: as do alimento, como ficaram gravadas. */
export interface FoodSubstitutesResponse {
  substituteIds: number[];
}

function withIds(ids: readonly number[] | undefined, added: readonly number[]): number[] {
  return [...new Set([...(ids ?? []), ...added])];
}

function withoutId(food: Food, id: number): Food {
  const substituteIds = (food.substituteIds ?? []).filter(other => other !== id);
  return { ...food, substituteIds: substituteIds.length > 0 ? substituteIds : undefined };
}

/**
 * Copia a lista ligando `foodId` a cada um de `substituteIds`, nos dois
 * sentidos, como o backend grava.
 */
export function linkSubstitutes(foods: readonly Food[], foodId: number, substituteIds: readonly number[]): Food[] {
  const linked = new Set(substituteIds);
  return foods.map(food => {
    if (food.id === foodId) {
      return { ...food, substituteIds: withIds(food.substituteIds, substituteIds) };
    }
    if (food.id !== undefined && linked.has(food.id)) {
      return { ...food, substituteIds: withIds(food.substituteIds, [foodId]) };
    }
    return food;
  });
}

/** Copia a lista desfazendo a ligação entre dois alimentos, nos dois sentidos. */
export function unlinkSubstitutes(foods: readonly Food[], foodId: number, substituteId: number): Food[] {
  return foods.map(food => {
    if (food.id === foodId) return withoutId(food, substituteId);
    if (food.id === substituteId) return withoutId(food, foodId);
    return food;
  });
}

/**
 * Copia a lista sem o alimento removido, tirando-o também das substituições
 * dos outros: o backend apaga as ligações junto com a prescrição.
 */
export function withoutFood(foods: readonly Food[], removedId: number): Food[] {
  return foods
    .filter(food => food.id !== removedId)
    .map(food => food.substituteIds?.includes(removedId) ? withoutId(food, removedId) : food);
}
