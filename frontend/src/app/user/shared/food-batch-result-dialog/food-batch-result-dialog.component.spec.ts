import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialog, MatDialogRef } from '@angular/material/dialog';
import { of } from 'rxjs';

import { environment } from '../../../../environments/environment';
import { Food } from '../../../shared/food';
import { MealFoodsBatchResponse } from '../../../shared/meal-foods-batch';
import { MealType } from '../../../shared/meal-type';
import { UserMealStore } from '../../../shared/user-meal.store';
import { FoodBatchResultDialogComponent, FoodBatchResultDialogData } from './food-batch-result-dialog.component';

describe('FoodBatchResultDialogComponent', () => {
  let component: FoodBatchResultDialogComponent;
  let fixture: ComponentFixture<FoodBatchResultDialogComponent>;
  let http: HttpTestingController;
  let dialogRef: { close: jasmine.Spy };

  const foods: Food[] = [
    { id: 0, name: 'Arroz branco', weight: 150, calories: 190, protein: 4, carbs: 42, fats: 0, quantity: 1 },
    { id: 0, name: 'Feijão carioca', weight: 100, calories: 76, protein: 5, carbs: 14, fats: 1, quantity: 1 },
  ];

  const photoData: FoodBatchResultDialogData = {
    source: { kind: 'photo', imageUrl: 'blob:foto' },
    foods,
    explanation: 'Arroz e feijão.',
    day: '2026-09-23',
  };

  // O MAT_DIALOG_DATA só pode ser trocado antes do primeiro inject/create.
  function setup(data: FoodBatchResultDialogData): void {
    TestBed.overrideProvider(MAT_DIALOG_DATA, { useValue: data });
    fixture = TestBed.createComponent(FoodBatchResultDialogComponent);
    component = fixture.componentInstance;
    http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  }

  beforeEach(async () => {
    dialogRef = { close: jasmine.createSpy('close') };

    await TestBed.configureTestingModule({
      imports: [FoodBatchResultDialogComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: dialogRef },
        { provide: MAT_DIALOG_DATA, useValue: photoData },
      ],
    }).compileComponents();
  });

  afterEach(() => {
    http.verify();
  });

  describe('por foto', () => {
    beforeEach(() => setup(photoData));

    it('mostra a foto e um card por alimento, sem refeição selecionada', () => {
      const el: HTMLElement = fixture.nativeElement;
      expect(el.querySelector('img')?.getAttribute('src')).toBe('blob:foto');
      expect(el.querySelectorAll('app-food-card').length).toBe(2);
      expect(component.mealType.value).toBeNull();
      expect(component.canSave()).toBeFalse();
      expect(component.totalCalories()).toBe(266);
    });

    it('remove um alimento da lista', () => {
      component.remove(0);
      fixture.detectChanges();

      expect(component.foods().map(f => f.name)).toEqual(['Feijão carioca']);
      expect(fixture.nativeElement.querySelectorAll('app-food-card').length).toBe(1);
    });

    it('aplica a edição devolvida pela dialog de edição', () => {
      const edited: Food = { ...foods[0], weight: 200, calories: 250, quantity: 2 };
      spyOn(TestBed.inject(MatDialog), 'open').and.returnValue({ afterClosed: () => of(edited) } as never);

      component.edit(0);

      expect(component.foods()[0]).toEqual(edited);
      expect(component.totalCalories()).toBe(250 * 2 + 76);
    });

    it('salva todos os alimentos na refeição escolhida e atualiza o store', () => {
      const store = TestBed.inject(UserMealStore);
      spyOn(store, 'addFoods');

      component.mealType.setValue(MealType.Lunch);
      expect(component.canSave()).toBeTrue();
      component.save();

      const req = http.expectOne(`${environment.apiBaseUrl}/meal/food/batch/new`);
      expect(req.request.method).toBe('POST');
      expect(req.request.body).toEqual({
        day: '2026-09-23',
        mealType: MealType.Lunch,
        foods: [
          { name: 'Arroz branco', weight: 150, calories: 190, protein: 4, carbs: 42, fats: 0, quantity: 1 },
          { name: 'Feijão carioca', weight: 100, calories: 76, protein: 5, carbs: 14, fats: 1, quantity: 1 },
        ],
      });

      const response: MealFoodsBatchResponse = {
        mealId: 7,
        day: '2026-09-23',
        mealType: MealType.Lunch,
        foods: [{ ...foods[0], id: 11 }, { ...foods[1], id: 12 }],
      };
      req.flush(response);

      expect(store.addFoods).toHaveBeenCalledWith(MealType.Lunch, 7, '2026-09-23', response.foods);
      expect(dialogRef.close).toHaveBeenCalledWith(true);
    });

    it('descartar fecha sem chamar o backend', () => {
      component.discard();
      expect(dialogRef.close).toHaveBeenCalledWith(false);
    });
  });

  describe('por voz', () => {
    beforeEach(() => setup({ ...photoData, source: { kind: 'voice', transcription: 'Almocei arroz e feijão' } }));

    it('mostra a transcrição no lugar da foto', () => {
      const el: HTMLElement = fixture.nativeElement;
      expect(el.querySelector('img')).toBeNull();
      expect(el.querySelector('blockquote')?.textContent).toContain('Almocei arroz e feijão');
      expect(el.querySelector('h2')?.textContent).toContain('Alimentos do áudio');
      expect(el.querySelectorAll('app-food-card').length).toBe(2);
    });
  });
});
