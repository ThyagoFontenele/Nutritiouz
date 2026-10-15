import { Component, computed, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import {
  MAT_DIALOG_DATA,
  MatDialogActions,
  MatDialogContent,
  MatDialogRef,
  MatDialogTitle,
} from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import { Food } from '../../../shared/food';
import {
  foodSearchKey,
  FoodSelectListComponent,
  FoodSelectOption,
} from '../../../shared/food-select-list/food-select-list.component';
import { FoodSubstitutesResponse } from '../../../shared/food-substitution';
import { SnackbarService } from '../../../shared/snackbar.service';
import { NutritionistService } from '../../nutritionist.service';

export interface FoodSubstitutesDialogData {
  patientId: number;
  food: Food;
  /** Alimentos do paciente que ainda não são substituição deste. */
  candidates: Food[];
}

/**
 * Escolha dos alimentos que o paciente pode usar no lugar de outro. Usa a mesma
 * lista da seleção em lote do paciente, sem os botões de - e +. Grava ao
 * confirmar e fecha com as substituições do alimento como ficaram; quem abriu
 * liga os dois lados na tela.
 */
@Component({
  selector: 'app-food-substitutes-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatIconModule,
    FoodSelectListComponent,
  ],
  templateUrl: './food-substitutes-dialog.component.html',
  styleUrl: './food-substitutes-dialog.component.scss',
})
export class FoodSubstitutesDialogComponent {
  readonly data = inject<FoodSubstitutesDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject<MatDialogRef<FoodSubstitutesDialogComponent, FoodSubstitutesResponse>>(MatDialogRef);
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  readonly #collator = new Intl.Collator('pt-BR', { sensitivity: 'base' });

  /**
   * Os que dividem refeição com o alimento vêm primeiro, por serem a troca
   * mais provável; depois, ordem alfabética.
   */
  readonly #options: FoodSelectOption[] = this.data.candidates
    .filter((food): food is Food & { id: number } => food.id !== undefined)
    .map(food => ({ id: food.id, food }))
    .sort((a, b) => {
      const sharesA = this.#sharesMeal(a.food) ? 0 : 1;
      const sharesB = this.#sharesMeal(b.food) ? 0 : 1;
      return sharesA - sharesB || this.#collator.compare(a.food.name, b.food.name);
    });

  readonly search = signal('');
  readonly selected = signal<ReadonlySet<number>>(new Set());
  readonly saving = signal(false);

  readonly hasCandidates = this.#options.length > 0;
  /** Sem candidatos, separa "todos já ligados" de "só existe este alimento". */
  readonly hasSubstitutes = (this.data.food.substituteIds?.length ?? 0) > 0;

  readonly items = computed(() => {
    const term = foodSearchKey(this.search().trim());
    if (!term) return this.#options;
    return this.#options.filter(item => foodSearchKey(item.food.name).includes(term));
  });

  toggle(id: number): void {
    const next = new Set(this.selected());
    if (next.has(id)) {
      next.delete(id);
    } else {
      next.add(id);
    }
    this.selected.set(next);
  }

  close(): void {
    this.#dialogRef.close();
  }

  confirm(): void {
    const foodIds = [...this.selected()];
    if (foodIds.length === 0 || this.saving()) return;

    this.saving.set(true);

    this.#nutritionistService.addPatientFoodSubstitutes(this.data.patientId, this.data.food.id!, foodIds).subscribe({
      next: response => {
        this.#snackbar.open(foodIds.length === 1 ? 'Substituição adicionada' : 'Substituições adicionadas');
        this.#dialogRef.close(response);
      },
      error: () => {
        this.saving.set(false);
        this.#snackbar.open('Erro ao adicionar substituições');
      },
    });
  }

  #sharesMeal(food: Food): boolean {
    return food.mealTypes?.some(type => this.data.food.mealTypes?.includes(type)) ?? false;
  }
}
