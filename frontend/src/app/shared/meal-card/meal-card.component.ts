import { Component, computed, input, viewChild } from '@angular/core';
import { MatExpansionModule, MatExpansionPanel } from '@angular/material/expansion';
import { MatIconModule } from '@angular/material/icon';

import { MealType } from '../meal-type';

/**
 * Card de uma refeição: o paciente o usa no diário e o nutricionista na aba
 * Refeições. O header mostra o ícone, o nome e as kcal registradas; com meta
 * definida mostra "X / Y kcal". Sem `calories` (aba do nutricionista, onde os
 * alimentos são opções e não somam) mostra só a meta, ou nada sem meta. Os
 * botões do header entram pelo slot `[mealCardActions]` e o corpo pelo
 * conteúdo padrão.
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
  /** Kcal registradas; `null` esconde o total e deixa só a meta. */
  calories = input<number | null>(null);
  targetCalories = input<number | null>(null);

  private readonly panel = viewChild.required(MatExpansionPanel);

  readonly overTarget = computed(() => {
    const target = this.targetCalories();
    const calories = this.calories();
    return target !== null && calories !== null && calories > target;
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
