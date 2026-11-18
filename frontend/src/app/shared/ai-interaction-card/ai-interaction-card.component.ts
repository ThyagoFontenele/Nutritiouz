import { Component, input } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatCardModule } from '@angular/material/card';
import { MatChipsModule } from '@angular/material/chips';
import { MatIconModule } from '@angular/material/icon';

import { AiFoodCardComponent } from '../ai-food-card/ai-food-card.component';
import {
  AiHistoryEntry,
  AiHistoryFoodItem,
  AiHistoryType,
  CalorieEquivRequest,
  FoodBatchRequest,
  ReplaceRequest,
  SuggestionRequest,
} from '../ai-history.model';
import { MealType, mealTypeLabel } from '../meal-type';

interface AiTypeMeta {
  label: string;
  icon: string;
}

/**
 * Bloco de uma interação com a IA: a solicitação do paciente e a resposta
 * gerada. É renderizado igual nas duas telas que mostram isso — o histórico do
 * nutricionista e a tela de feedback do paciente — então qualquer ajuste aqui
 * vale para as duas.
 *
 * O componente não sabe o que é feedback de propósito. Quem precisa acrescentar
 * algo ao card (controles de avaliação, exibição do feedback) projeta via
 * `ng-content`, e assim este arquivo continua servindo os dois perfis sem
 * conhecer nenhum dos dois.
 */
@Component({
  selector: 'app-ai-interaction-card',
  templateUrl: './ai-interaction-card.component.html',
  styleUrl: './ai-interaction-card.component.scss',
  imports: [
    DatePipe,
    MatCardModule,
    MatChipsModule,
    MatIconModule,
    AiFoodCardComponent,
  ],
})
export class AiInteractionCardComponent {
  entry = input.required<AiHistoryEntry>();

  // Exposto para o template poder fazer o switch pelo tipo.
  readonly AiHistoryType = AiHistoryType;

  readonly #typeMeta: Record<AiHistoryType, AiTypeMeta> = {
    [AiHistoryType.FoodSuggestion]: { label: 'Sugestão de alimento', icon: 'lightbulb' },
    [AiHistoryType.FoodReplace]: { label: 'Substituição de alimento', icon: 'swap_horiz' },
    [AiHistoryType.FoodCalorieEquiv]: { label: 'Equivalência calórica', icon: 'sync_alt' },
    [AiHistoryType.FoodPhoto]: { label: 'Registro por foto', icon: 'photo_camera' },
    [AiHistoryType.FoodText]: { label: 'Registro por descrição', icon: 'edit_note' },
  };

  typeMeta(type: AiHistoryType): AiTypeMeta {
    return this.#typeMeta[type] ?? { label: 'Consulta de IA', icon: 'auto_awesome' };
  }

  // strictTemplates não estreita a união dentro de um @switch, daí os casts.
  asSuggestion(entry: AiHistoryEntry): SuggestionRequest {
    return entry.request as SuggestionRequest;
  }

  asReplace(entry: AiHistoryEntry): ReplaceRequest {
    return entry.request as ReplaceRequest;
  }

  asCalorieEquiv(entry: AiHistoryEntry): CalorieEquivRequest {
    return entry.request as CalorieEquivRequest;
  }

  asFoodBatch(entry: AiHistoryEntry): FoodBatchRequest {
    return entry.request as FoodBatchRequest;
  }

  isFoodBatch(entry: AiHistoryEntry): boolean {
    return entry.type === AiHistoryType.FoodPhoto || entry.type === AiHistoryType.FoodText;
  }

  mealLabel(type: MealType): string {
    return mealTypeLabel(type);
  }

  /**
   * Se o paciente mudou a estimativa antes de salvar: editou, removeu ou mudou
   * a quantidade de algum alimento. A comparação ignora a ordem, porque
   * remover um item desloca os seguintes.
   */
  wasAdjusted(entry: AiHistoryEntry): boolean {
    const registered = this.asFoodBatch(entry).registered ?? [];
    const key = (food: AiHistoryFoodItem, quantity: number): string =>
      [food.name, food.weight ?? 0, food.calories ?? 0, food.protein ?? 0, food.carbs ?? 0, food.fats ?? 0, quantity].join('|');

    const suggested = entry.items.map(item => key(item, 1)).sort();
    const saved = registered.map(food => key(food, food.quantity)).sort();
    return suggested.length !== saved.length || suggested.some((value, i) => value !== saved[i]);
  }
}
