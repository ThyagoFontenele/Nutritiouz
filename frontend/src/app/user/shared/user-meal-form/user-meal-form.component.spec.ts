import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';
import { MatAutocompleteSelectedEvent } from '@angular/material/autocomplete';

import { environment } from '../../../../environments/environment';

import { Food } from '../../../shared/food';
import { MealType } from '../../../shared/meal-type';
import { UserMealStore } from '../../../shared/user-meal.store';
import { UserMealFormComponent } from './user-meal-form.component';

describe('UserMealFormComponent', () => {
  const aiFood: Food = {
    id: 0,
    name: 'Arroz, feijão e frango',
    weight: 370,
    calories: 520,
    protein: 38,
    carbs: 60,
    fats: 12,
    quantity: 1,
  };

  function create(data: object): UserMealFormComponent {
    TestBed.configureTestingModule({
      imports: [UserMealFormComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: { close: jasmine.createSpy('close') } },
        { provide: MAT_DIALOG_DATA, useValue: data },
      ],
    });

    const fixture = TestBed.createComponent(UserMealFormComponent);
    fixture.detectChanges();
    return fixture.componentInstance;
  }

  it('pré-preenchido pela IA (id 0) abre como registro, sem refeição selecionada', () => {
    const component = create({ food: aiFood, day: '2026-09-23' });

    expect(component.isEditMode).toBeFalse();
    expect(component.mealForm.controls.mealType.hasError('required')).toBeTrue();
    expect(component.mealForm.valid).toBeFalse();

    const food = component.mealForm.controls.food.getRawValue();
    expect(food.name).toBe(aiFood.name);
    expect(food.weight).toBe(aiFood.weight);
    expect(food.calories).toBe(aiFood.calories);
    expect(component.mealForm.controls.food.controls.calories.enabled).toBeTrue();

    component.mealForm.controls.mealType.setValue(MealType.Lunch);
    expect(component.mealForm.valid).toBeTrue();
  });

  it('alimento já salvo (id > 0) continua em modo edição', () => {
    const component = create({ food: { ...aiFood, id: 42 }, day: '2026-09-23', mealType: MealType.Dinner });

    expect(component.isEditMode).toBeTrue();
    expect(component.mealForm.controls.mealType.value).toBe(MealType.Dinner);
  });

  describe('recálculo pelo peso', () => {
    const arroz: Food = { id: 7, name: 'Arroz branco', weight: 150, calories: 195, protein: 4, carbs: 42, fats: 1, quantity: 1 };

    function select(component: UserMealFormComponent, food: Food): void {
      component.selectFood({ option: { value: food } } as MatAutocompleteSelectedEvent);
    }

    it('escolher no autocomplete e mudar o peso recalcula os macros', () => {
      const component = create({ day: '2026-09-27' });
      select(component, arroz);
      expect(component.portion.active()).toBeTrue();

      component.mealForm.controls.food.controls.weight.setValue(100);

      const food = component.mealForm.controls.food.getRawValue();
      expect(food).toEqual(jasmine.objectContaining({ weight: 100, calories: 130, protein: 3, carbs: 28, fats: 1 }));
    });

    it('editar um item recalcula a partir dele', () => {
      const component = create({ food: arroz, day: '2026-09-27', mealType: MealType.Lunch });

      component.mealForm.controls.food.controls.weight.setValue(300);

      expect(component.mealForm.controls.food.controls.calories.value).toBe(390);
    });

    it('sem porção de referência, o peso não mexe nos macros', () => {
      const component = create({ day: '2026-09-27' });
      component.mealForm.controls.food.controls.name.setValue('Mandioca');
      component.mealForm.controls.food.controls.weight.setValue(100);
      component.mealForm.controls.food.controls.calories.setValue(125);
      component.mealForm.controls.food.controls.protein!.setValue(1);
      component.mealForm.controls.food.controls.carbs!.setValue(30);
      component.mealForm.controls.food.controls.fats!.setValue(0);

      // Com os quatro macros digitados, eles viram a referência.
      component.mealForm.controls.food.controls.weight.setValue(200);
      expect(component.mealForm.controls.food.controls.calories.value).toBe(250);
    });

    it('quando a edição vira nova porção, tira o item antigo da tela', () => {
      const component = create({ food: arroz, day: '2026-09-27', mealType: MealType.Lunch });
      const store = TestBed.inject(UserMealStore);
      spyOn(store, 'removeFood');
      spyOn(store, 'addFood');

      component.mealForm.controls.food.controls.weight.setValue(100);
      component.save();

      const req = TestBed.inject(HttpTestingController).expectOne(`${environment.apiBaseUrl}/meal/food`);
      expect(req.request.body.food).toEqual(jasmine.objectContaining({ id: 7, weight: 100, calories: 130 }));

      const saved: Food = { ...arroz, id: 12, weight: 100, calories: 130, protein: 3, carbs: 28 };
      req.flush({ mealType: MealType.Lunch, mealId: 3, food: saved, replacedFoodId: 7 });

      expect(store.removeFood).toHaveBeenCalledWith(3, 7);
      expect(store.addFood).toHaveBeenCalledWith(jasmine.objectContaining({ mealId: 3 }), saved);
    });
  });
});
