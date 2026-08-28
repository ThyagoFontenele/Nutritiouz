import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MAT_DIALOG_DATA, MatDialogRef } from '@angular/material/dialog';

import { environment } from '../../../../environments/environment';
import { Food } from '../../../shared/food';
import { MealType } from '../../../shared/meal-type';
import { FoodPickerDialogComponent } from './food-picker-dialog.component';

describe('FoodPickerDialogComponent', () => {
  let component: FoodPickerDialogComponent;
  let fixture: ComponentFixture<FoodPickerDialogComponent>;
  let http: HttpTestingController;
  let dialogRef: { close: jasmine.Spy };

  const catalog: Food[] = [
    { id: 1, name: 'Arroz branco', weight: 100, calories: 130, protein: 3, carbs: 28, fats: 1 },
    { id: 2, name: 'Feijão', weight: 100, calories: 76, protein: 5, carbs: 14, fats: 1 },
    { id: 3, name: 'Brócolis', weight: 100, calories: 35, protein: 3, carbs: 7, fats: 0, byNutritionist: true },
  ];

  /** Descarrega o GET /food que o componente dispara no construtor. */
  function flushCatalog(foods: Food[] = catalog): void {
    http.expectOne(`${environment.apiBaseUrl}/food`).flush(foods);
    fixture.detectChanges();
  }

  beforeEach(async () => {
    dialogRef = { close: jasmine.createSpy('close') };

    await TestBed.configureTestingModule({
      imports: [FoodPickerDialogComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: dialogRef },
        { provide: MAT_DIALOG_DATA, useValue: { mealType: MealType.Breakfast, day: '2026-08-26' } },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(FoodPickerDialogComponent);
    component = fixture.componentInstance;
    http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
  });

  it('should create', () => {
    flushCatalog();
    expect(component).toBeTruthy();
  });

  it('carrega o catálogo e começa sem nada selecionado', () => {
    flushCatalog();

    expect(component.loading()).toBeFalse();
    expect(component.hasFoods()).toBeTrue();
    expect(component.filtered().length).toBe(3);
    expect(component.selectedCount()).toBe(0);
  });

  it('alterna a seleção de um alimento', () => {
    flushCatalog();

    component.toggle(1);
    expect(component.isSelected(1)).toBeTrue();
    expect(component.quantityOf(1)).toBe(1);

    component.toggle(1);
    expect(component.isSelected(1)).toBeFalse();
    expect(component.selectedCount()).toBe(0);
  });

  it('respeita o piso de 1 ao diminuir a quantidade', () => {
    flushCatalog();
    component.toggle(1);

    expect(component.canDecrease(1)).toBeFalse();

    component.changeQuantity(1, -1);
    expect(component.quantityOf(1)).toBe(1);

    component.changeQuantity(1, 2);
    expect(component.quantityOf(1)).toBe(3);
    expect(component.canDecrease(1)).toBeTrue();
  });

  it('filtra por nome ignorando acento e caixa', () => {
    flushCatalog();

    component.search.set('brocolis');
    expect(component.filtered().map(item => item.id)).toEqual([3]);

    component.clearSearch();
    expect(component.filtered().length).toBe(3);
  });

  it('preserva a seleção feita antes de filtrar', () => {
    flushCatalog();

    component.toggle(1);
    component.search.set('feijao');

    expect(component.filtered().map(item => item.id)).toEqual([2]);
    expect(component.isSelected(1)).toBeTrue();
    expect(component.selectedCount()).toBe(1);
  });

  it('envia apenas id e quantidade dos selecionados e fecha ao confirmar', () => {
    flushCatalog();

    component.toggle(1);
    component.toggle(3);
    component.changeQuantity(3, 1);
    component.confirm();

    const request = http.expectOne(`${environment.apiBaseUrl}/meal/food/batch`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({
      day: '2026-08-26',
      mealType: MealType.Breakfast,
      foods: [
        { id: 1, quantity: 1 },
        { id: 3, quantity: 2 },
      ],
    });

    request.flush({
      mealId: 10,
      day: '2026-08-26',
      mealType: MealType.Breakfast,
      foods: [
        { ...catalog[0], quantity: 1 },
        { ...catalog[2], quantity: 2 },
      ],
    });

    expect(dialogRef.close).toHaveBeenCalled();
  });

  it('não dispara requisição quando nada está selecionado', () => {
    flushCatalog();

    component.confirm();

    http.expectNone(`${environment.apiBaseUrl}/meal/food/batch`);
  });

  it('mostra estado de erro quando o catálogo falha', () => {
    http.expectOne(`${environment.apiBaseUrl}/food`)
      .flush('boom', { status: 500, statusText: 'Server Error' });
    fixture.detectChanges();

    expect(component.loading()).toBeFalse();
    expect(component.error()).toBeTruthy();
    expect(component.hasFoods()).toBeFalse();
  });

  it('mostra estado vazio quando o catálogo volta sem alimentos', () => {
    flushCatalog([]);

    expect(component.hasFoods()).toBeFalse();
    expect(component.error()).toBeNull();
  });
});
