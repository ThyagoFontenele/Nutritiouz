import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { Food } from '../../../shared/food';
import { MealType } from '../../../shared/meal-type';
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
});
