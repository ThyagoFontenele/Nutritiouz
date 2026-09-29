import { DestroyRef } from '@angular/core';
import { FormControl } from '@angular/forms';

import { PortionControls, PortionScaler, scalePortion } from './portion-scaler';

describe('scalePortion', () => {
  it('escala os macros proporcionalmente ao peso e arredonda para inteiro', () => {
    expect(scalePortion({ weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1 }, 100))
      .toEqual({ weight: 100, calories: 130, protein: 3, carbs: 28, fats: 1 });
  });
});

describe('PortionScaler', () => {
  let controls: PortionControls;
  let scaler: PortionScaler;
  let destroy: () => void;

  beforeEach(() => {
    controls = {
      weight: new FormControl<number | null>(150),
      calories: new FormControl<number | null>(195),
      protein: new FormControl<number | null>(4),
      carbs: new FormControl<number | null>(42),
      fats: new FormControl<number | null>(1),
    };
    const callbacks: (() => void)[] = [];
    const destroyRef = { onDestroy: (fn: () => void) => callbacks.push(fn) } as unknown as DestroyRef;
    destroy = () => callbacks.forEach(fn => fn());
    scaler = new PortionScaler(controls, destroyRef);
  });

  afterEach(() => destroy());

  const macros = () => ({
    calories: controls.calories.value,
    protein: controls.protein.value,
    carbs: controls.carbs.value,
    fats: controls.fats.value,
  });

  it('sem referência, mudar o peso não mexe nos macros', () => {
    controls.weight.setValue(300);
    expect(macros()).toEqual({ calories: 195, protein: 4, carbs: 42, fats: 1 });
    expect(scaler.active()).toBeFalse();
  });

  it('recalcula a partir da referência, sem acumular arredondamento ao digitar', () => {
    scaler.setBase({ weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1 });

    // Digitar "100" passa por 1 e 10 antes de chegar em 100.
    for (const weight of [1, 10, 100]) {
      controls.weight.setValue(weight);
    }
    expect(macros()).toEqual({ calories: 130, protein: 3, carbs: 28, fats: 1 });

    controls.weight.setValue(150);
    expect(macros()).toEqual({ calories: 195, protein: 4, carbs: 42, fats: 1 });
  });

  it('um macro corrigido à mão vira a nova referência', () => {
    scaler.setBase({ weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1 });

    controls.calories.setValue(210);
    controls.weight.setValue(300);

    expect(controls.calories.value).toBe(420);
    expect(controls.carbs.value).toBe(84);
  });

  it('patch do componente não é lido como edição do usuário', () => {
    scaler.setBase({ weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1 });

    scaler.patch(() => {
      controls.weight.setValue(100);
      controls.calories.setValue(999);
    });
    controls.weight.setValue(300);

    // A referência continua a porção de 150g, não o 999 do patch.
    expect(controls.calories.value).toBe(390);
  });

  it('peso vazio não zera os macros', () => {
    scaler.setBase({ weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1 });

    controls.weight.setValue(null);
    expect(controls.calories.value).toBe(195);
  });
});
