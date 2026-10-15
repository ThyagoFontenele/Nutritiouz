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
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { Food } from '../../../shared/food';
import {
  foodSearchKey,
  FoodSelectListComponent,
  FoodSelectOption,
} from '../../../shared/food-select-list/food-select-list.component';
import { MealFoodsBatchItem } from '../../../shared/meal-foods-batch';
import { MealType } from '../../../shared/meal-type';
import { SnackbarService } from '../../../shared/snackbar.service';
import { UserMealStore } from '../../../shared/user-meal.store';
import { UserMealService } from '../../user-meal.service';

export interface FoodPickerDialogData {
  mealType: MealType;
  day: string;
}

/** Alimento do catálogo com id garantido e chave de busca já normalizada. */
interface PickerFood {
  id: number;
  food: Food;
  searchKey: string;
}

const MIN_QUANTITY = 1;
const MAX_QUANTITY = 99;

@Component({
  selector: 'app-food-picker-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatIconModule,
    MatProgressSpinnerModule,
    FoodSelectListComponent,
  ],
  templateUrl: './food-picker-dialog.component.html',
  styleUrl: './food-picker-dialog.component.scss',
})
export class FoodPickerDialogComponent {
  readonly #data = inject<FoodPickerDialogData>(MAT_DIALOG_DATA);
  readonly #dialogRef = inject(MatDialogRef<FoodPickerDialogComponent>);
  readonly #userMealService = inject(UserMealService);
  readonly #snackbar = inject(SnackbarService);
  readonly #mealStore = inject(UserMealStore);

  readonly #collator = new Intl.Collator('pt-BR', { sensitivity: 'base' });
  readonly #foods = signal<PickerFood[]>([]);

  readonly maxQuantity = MAX_QUANTITY;

  readonly loading = signal(true);
  readonly saving = signal(false);
  readonly error = signal<string | null>(null);
  readonly search = signal('');

  /** foodId -> quantidade. Sempre substituído por um Map novo, nunca mutado. */
  readonly selected = signal<ReadonlyMap<number, number>>(new Map());

  /** Ids que já estavam na refeição quando a dialog abriu. */
  readonly alreadyInMeal = signal<ReadonlySet<number>>(new Set());

  readonly hasFoods = computed(() => this.#foods().length > 0);
  readonly selectedCount = computed(() => this.selected().size);
  readonly selectedIds = computed<ReadonlySet<number>>(() => new Set(this.selected().keys()));

  readonly mealLabel = computed(
    () => this.#mealStore.meals().find(meal => meal.type === this.#data.mealType)?.label ?? ''
  );

  readonly filtered = computed(() => {
    const term = foodSearchKey(this.search().trim());
    const foods = term ? this.#foods().filter(item => item.searchKey.includes(term)) : this.#foods();
    const target = this.#data.mealType;

    return [...foods].sort((a, b) => {
      const rankA = this.#rankFor(a.food, target);
      const rankB = this.#rankFor(b.food, target);

      if (rankA !== rankB) {
        return rankA - rankB;
      }

      return this.#collator.compare(a.food.name, b.food.name);
    });
  });

  /** As linhas da lista, com o aviso de quem já estava na refeição. */
  readonly options = computed<FoodSelectOption[]>(() =>
    this.filtered().map(item => ({
      id: item.id,
      food: item.food,
      hint: this.wasInMeal(item.id) ? 'na refeição' : undefined,
    }))
  );

  /**
   * Ordem do registro em lote, em 3 níveis para a refeição-alvo:
   *   0 = marcado pelo nutricionista para esta refeição;
   *   1 = o paciente já registrou o alimento nesta refeição;
   *   2 = só tem relação com outras refeições.
   * Nada é escondido — apenas ordenado.
   */
  #rankFor(food: Food, target: MealType): number {
    if (food.mealTypes?.includes(target)) {
      return 0;
    }
    if (food.usedInMealTypes?.includes(target)) {
      return 1;
    }
    return 2;
  }

  constructor() {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);

    this.#userMealService.listFoods().subscribe({
      next: foods => {
        const items: PickerFood[] = [];
        for (const food of foods) {
          if (food.id !== undefined) {
            items.push({ id: food.id, food, searchKey: foodSearchKey(food.name) });
          }
        }

        this.#foods.set(items);
        this.#seedSelection(items);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Não foi possível carregar seus alimentos.');
        this.loading.set(false);
      },
    });
  }

  isSelected(id: number): boolean {
    return this.selected().has(id);
  }

  wasInMeal(id: number): boolean {
    return this.alreadyInMeal().has(id);
  }

  quantityOf(id: number): number {
    return this.selected().get(id) ?? MIN_QUANTITY;
  }

  canDecrease(id: number): boolean {
    return this.quantityOf(id) > MIN_QUANTITY;
  }

  canIncrease(id: number): boolean {
    return this.quantityOf(id) < MAX_QUANTITY;
  }

  toggle(id: number): void {
    const next = new Map(this.selected());

    if (next.has(id)) {
      next.delete(id);
    } else {
      next.set(id, MIN_QUANTITY);
    }

    this.selected.set(next);
  }

  changeQuantity(id: number, delta: number): void {
    const current = this.selected().get(id);
    if (current === undefined) {
      return;
    }

    const next = new Map(this.selected());
    next.set(id, this.#clamp(current + delta));
    this.selected.set(next);
  }

  clearSearch(): void {
    this.search.set('');
  }

  close(): void {
    this.#dialogRef.close();
  }

  confirm(): void {
    const foods: MealFoodsBatchItem[] = [...this.selected()].map(([id, quantity]) => ({ id, quantity }));

    if (foods.length === 0 || this.saving()) {
      return;
    }

    this.saving.set(true);

    this.#userMealService
      .saveFoodsBatch({ day: this.#data.day, mealType: this.#data.mealType, foods })
      .subscribe({
        next: response => {
          this.#mealStore.addFoods(response.mealType, response.mealId, response.day, response.foods);
          this.#snackbar.open(
            response.foods.length === 1 ? 'Alimento adicionado' : 'Alimentos adicionados'
          );
          this.#dialogRef.close();
        },
        error: e => {
          this.saving.set(false);

          // e.error é null numa falha de rede; sem o encadeamento opcional a
          // própria notificação de erro estouraria.
          const errorCode = e?.error?.errorCode;
          const message = e?.error?.message;

          if (message && errorCode !== 500) {
            this.#snackbar.open(message);
            return;
          }

          this.#snackbar
            .open('Erro ao adicionar alimentos', 'Tentar novamente')
            .onAction()
            .subscribe(() => this.confirm());
        },
      });
  }

  /**
   * Pré-marca os alimentos que já estão na refeição, com a quantidade atual.
   * Lê da store em vez de refazer GET /meal porque a tela do dia acabou de
   * carregar isso, e um refetch poderia correr com um saveFood em voo. Só
   * pré-marca ids presentes na lista, para não montar uma seleção que o endpoint
   * de lote depois recusaria.
   */
  #seedSelection(items: PickerFood[]): void {
    const meal = this.#mealStore.meals().find(m => m.type === this.#data.mealType);
    if (!meal) {
      return;
    }

    const available = new Set(items.map(item => item.id));
    const selection = new Map<number, number>();
    const inMeal = new Set<number>();

    for (const food of meal.foods) {
      if (food.id === undefined || !available.has(food.id)) {
        continue;
      }

      selection.set(food.id, this.#clamp(food.quantity ?? MIN_QUANTITY));
      inMeal.add(food.id);
    }

    this.selected.set(selection);
    this.alreadyInMeal.set(inMeal);
  }

  #clamp(quantity: number): number {
    return Math.min(MAX_QUANTITY, Math.max(MIN_QUANTITY, Math.trunc(quantity)));
  }
}
