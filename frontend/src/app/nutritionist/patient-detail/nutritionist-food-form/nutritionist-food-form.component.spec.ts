import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { Food } from '../../../shared/food';
import { MealType } from '../../../shared/meal-type';
import { NutritionistFoodFormComponent, NutritionistFoodFormData } from './nutritionist-food-form.component';

describe('NutritionistFoodFormComponent', () => {
  let fixture: ComponentFixture<NutritionistFoodFormComponent>;
  let component: NutritionistFoodFormComponent;

  async function setup(data: NutritionistFoodFormData): Promise<void> {
    await TestBed.configureTestingModule({
      imports: [NutritionistFoodFormComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MAT_DIALOG_DATA, useValue: data },
        { provide: MatDialogRef, useValue: { close: jasmine.createSpy('close') } },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(NutritionistFoodFormComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  }

  function errorShown(): boolean {
    return (fixture.nativeElement as HTMLElement).querySelector('.meal-types-error') !== null;
  }

  it('exige ao menos uma refeição', async () => {
    await setup({ patientId: 7 });

    expect(component.foodForm.controls.mealTypes.hasError('required')).toBeTrue();
    expect(errorShown()).toBeTrue();
  });

  it('criado pelo card já vem com a refeição dele, que não pode ser desmarcada', async () => {
    await setup({ patientId: 7, mealType: MealType.Lunch });

    expect(component.foodForm.controls.mealTypes.value).toEqual([MealType.Lunch]);
    expect(component.foodForm.controls.mealTypes.valid).toBeTrue();
    expect(component.isOnlySelectedMealType(MealType.Lunch)).toBeTrue();
    expect(component.isOnlySelectedMealType(MealType.Dinner)).toBeFalse();
  });

  it('com duas refeições marcadas qualquer uma pode ser desmarcada', async () => {
    const food: Food = {
      id: 1, name: 'Arroz', weight: 100, calories: 130, protein: 3, carbs: 28, fats: 0,
      mealTypes: [MealType.Lunch, MealType.Dinner],
    };
    await setup({ patientId: 7, food });

    expect(component.isOnlySelectedMealType(MealType.Lunch)).toBeFalse();
    expect(component.isOnlySelectedMealType(MealType.Dinner)).toBeFalse();
    expect(errorShown()).toBeFalse();
  });
});
