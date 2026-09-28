import { DestroyRef, signal } from '@angular/core';
import { AbstractControl } from '@angular/forms';
import { Subscription } from 'rxjs';

/** Peso de uma porção e os macros dela. */
export interface FoodPortion {
  weight: number;
  calories: number;
  protein: number;
  carbs: number;
  fats: number;
}

/** Os mesmos macros para outro peso, proporcionais e inteiros (como o backend guarda). */
export function scalePortion(base: FoodPortion, weight: number): FoodPortion {
  const ratio = weight / base.weight;
  return {
    weight,
    calories: Math.round(base.calories * ratio),
    protein: Math.round(base.protein * ratio),
    carbs: Math.round(base.carbs * ratio),
    fats: Math.round(base.fats * ratio),
  };
}

export interface PortionControls {
  weight: AbstractControl<number | null>;
  calories: AbstractControl<number | null>;
  protein: AbstractControl<number | null>;
  carbs: AbstractControl<number | null>;
  fats: AbstractControl<number | null>;
}

const MACROS = ['calories', 'protein', 'carbs', 'fats'] as const;

/**
 * Recalcula os macros de um formulário quando o peso muda, proporcionalmente
 * a uma porção de referência: a escolhida no autocomplete, a que a IA
 * preencheu ou a que o usuário está editando.
 *
 * A conta parte sempre da referência, e não do valor anterior, para digitar
 * "150" (que passa por 1 e 15) não acumular arredondamento. Se o usuário
 * corrigir um macro à mão, a referência passa a ser o que ele digitou.
 */
export class PortionScaler {
  readonly #controls: PortionControls;
  readonly #subscriptions: Subscription[] = [];
  #base: FoodPortion | null = null;
  #applying = false;

  /** Se há referência: sem ela, mudar o peso não mexe nos macros. */
  readonly active = signal(false);

  constructor(controls: PortionControls, destroyRef: DestroyRef) {
    this.#controls = controls;

    this.#subscriptions.push(controls.weight.valueChanges.subscribe(weight => this.#onWeightChange(weight)));
    for (const macro of MACROS) {
      this.#subscriptions.push(controls[macro].valueChanges.subscribe(() => this.#onMacroEdited()));
    }

    destroyRef.onDestroy(() => this.#subscriptions.forEach(s => s.unsubscribe()));
  }

  /** Define a porção de referência (null desliga o recálculo). */
  setBase(portion: FoodPortion | null): void {
    this.#base = portion && portion.weight > 0 ? { ...portion } : null;
    this.active.set(this.#base !== null);
  }

  /**
   * Roda um patch do próprio componente (seleção no autocomplete, resposta da
   * IA) sem que ele seja lido como edição do usuário.
   */
  patch(fn: () => void): void {
    this.#applying = true;
    try {
      fn();
    } finally {
      this.#applying = false;
    }
  }

  #onWeightChange(weight: number | null): void {
    if (this.#applying || !this.#base || !weight || weight <= 0) return;

    const scaled = scalePortion(this.#base, weight);
    this.patch(() => {
      for (const macro of MACROS) {
        this.#controls[macro].setValue(scaled[macro]);
      }
    });
  }

  #onMacroEdited(): void {
    if (this.#applying) return;

    const weight = this.#controls.weight.value;
    const values = MACROS.map(macro => this.#controls[macro].value);
    if (!weight || weight <= 0 || values.some(value => value === null)) {
      this.setBase(null);
      return;
    }

    const [calories, protein, carbs, fats] = values as number[];
    this.setBase({ weight, calories, protein, carbs, fats });
  }
}
