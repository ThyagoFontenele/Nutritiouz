import { Component, computed, input, viewChild } from '@angular/core';
import { MatExpansionModule, MatExpansionPanel } from '@angular/material/expansion';
import { MatIconModule } from '@angular/material/icon';

import { MealType } from '../meal-type';

/** Quanto, em kcal, o total pode passar do limite da refeição antes de ficar vermelho. */
export const MEAL_LIMIT_TOLERANCE = 50;

/**
 * Card de uma refeição: o paciente o usa no diário e o nutricionista na aba
 * Refeições. O header mostra o ícone, o nome e as kcal registradas; com limite
 * definido mostra "X / Y kcal", em vermelho quando passa do limite em mais de
 * MEAL_LIMIT_TOLERANCE. Sem `calories` (aba
 * do nutricionista, onde os alimentos são opções e não somam) mostra só o
 * limite, ou nada sem limite. Os
 * botões do header entram pelo slot `[mealCardActions]` e o corpo pelo
 * conteúdo padrão. Com `expandable` em `false` (aba do nutricionista, que só
 * configura a refeição) o card não abre e fica só o header.
 *
 * Funciona dentro de um `<mat-accordion>` do componente pai: o painel acha o
 * accordion pelo injector do elemento hospedeiro.
 */
@Component({
  selector: 'app-meal-card',
  templateUrl: './meal-card.component.html',
  styleUrl: './meal-card.component.scss',
  imports: [MatExpansionModule, MatIconModule],
})
export class MealCardComponent {
  type = input.required<MealType>();
  label = input.required<string>();
  /** Kcal registradas; `null` esconde o total e deixa só o limite. */
  calories = input<number | null>(null);
  targetCalories = input<number | null>(null);
  expandable = input(true);

  private readonly panel = viewChild.required(MatExpansionPanel);

  readonly overLimit = computed(() => {
    const target = this.targetCalories();
    const calories = this.calories();
    return target !== null && calories !== null && calories - target > MEAL_LIMIT_TOLERANCE;
  });

  readonly icon = computed(() => {
    switch (this.type()) {
      case MealType.Breakfast:
        return 'coffee';
      case MealType.Lunch:
        return 'meal_lunch';
      case MealType.Dinner:
        return 'meal_dinner';
      case MealType.Snack:
      default:
        return 'cookie';
    }
  });

  readonly mealClass = computed(() => {
    switch (this.type()) {
      case MealType.Breakfast:
        return 'meal-breakfast';
      case MealType.Lunch:
        return 'meal-lunch';
      case MealType.Dinner:
        return 'meal-dinner';
      case MealType.Snack:
      default:
        return 'meal-snack';
    }
  });

  /** Abre o card, para quem adiciona alimento pelo header ver o resultado. */
  open(): void {
    this.panel().open();
  }
}
