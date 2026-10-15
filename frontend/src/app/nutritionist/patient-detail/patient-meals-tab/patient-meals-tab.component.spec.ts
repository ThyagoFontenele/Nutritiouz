import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { of } from 'rxjs';

import { environment } from '../../../../environments/environment';
import { Food } from '../../../shared/food';
import { MealType } from '../../../shared/meal-type';
import { EMPTY_NUTRITION_GOALS, NutritionGoals } from '../../../shared/nutrition-goals';
import { PatientMealsTabComponent } from './patient-meals-tab.component';

describe('PatientMealsTabComponent', () => {
  const foodsUrl = `${environment.apiBaseUrl}/nutritionist/patients/7/foods`;
  const notesUrl = `${environment.apiBaseUrl}/nutritionist/patients/7/meal-notes`;

  const rice: Food = { id: 1, name: 'Arroz', weight: 100, calories: 130, protein: 3, carbs: 28, fats: 0, mealTypes: [MealType.Lunch, MealType.Dinner] };
  const egg: Food = { id: 2, name: 'Ovo', weight: 50, calories: 70, protein: 6, carbs: 0, fats: 5, mealTypes: [MealType.Breakfast] };
  const apple: Food = { id: 3, name: 'Maçã', weight: 120, calories: 60, protein: 0, carbs: 15, fats: 0, mealTypes: [] };

  let fixture: ComponentFixture<PatientMealsTabComponent>;
  let component: PatientMealsTabComponent;
  let http: HttpTestingController;
  // O que o diálogo aberto devolve: true/false na confirmação, { calories } na
  // meta, { notes } na anotação.
  let dialogResult: unknown;

  beforeEach(async () => {
    dialogResult = true;
    await TestBed.configureTestingModule({
      imports: [PatientMealsTabComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    }).compileComponents();

    // Os diálogos respondem na hora, sem abrir nada.
    spyOn(TestBed.inject(MatDialog), 'open').and.callFake(
      () => ({ afterClosed: () => of(dialogResult) }) as ReturnType<MatDialog['open']>,
    );

    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(PatientMealsTabComponent);
    component = fixture.componentInstance;
    const goals: NutritionGoals = { ...EMPTY_NUTRITION_GOALS, meals: [{ mealType: MealType.Lunch, calories: 600 }] };
    fixture.componentRef.setInput('patientId', 7);
    fixture.componentRef.setInput('goals', goals);
    fixture.detectChanges();

    http.expectOne(foodsUrl).flush([rice, egg, apple]);
    http.expectOne(notesUrl).flush([{ mealType: MealType.Dinner, notes: 'Legumes à vontade' }]);
    fixture.detectChanges();
  });

  afterEach(() => http.verify());

  function meal(type: MealType) {
    return component.meals().find(m => m.type === type)!;
  }

  it('agrupa os alimentos nos cards das refeições marcadas', () => {
    expect(component.meals().map(m => m.type)).toEqual([MealType.Breakfast, MealType.Lunch, MealType.Snack, MealType.Dinner]);
    expect(meal(MealType.Lunch).foods).toEqual([rice]);
    expect(meal(MealType.Dinner).foods).toEqual([rice]);
    expect(meal(MealType.Breakfast).foods).toEqual([egg]);
    expect(meal(MealType.Snack).foods).toEqual([]);
    expect(component.untaggedFoods()).toEqual([apple]);
  });

  it('traz a meta da refeição e soma só as metas no total do dia', () => {
    expect(meal(MealType.Lunch).target).toBe(600);
    expect(meal(MealType.Dinner).target).toBeNull();
    expect(component.mealGoalsTotal()).toBe(600);
  });

  it('não soma as kcal dos alimentos no card', () => {
    const header = (fixture.nativeElement as HTMLElement).querySelectorAll('app-meal-card .meal-calories');
    expect(Array.from(header).map(span => span.textContent!.trim())).toEqual(['600 kcal por dia']);
  });

  it('remove só a tag quando o alimento está em outras refeições', () => {
    component.confirmRemove(rice, MealType.Lunch);

    const req = http.expectOne(`${foodsUrl}/1`);
    expect(req.request.method).toBe('PUT');
    expect(req.request.body.mealTypes).toEqual([MealType.Dinner]);
    req.flush({ ...rice, mealTypes: [MealType.Dinner] });

    expect(meal(MealType.Lunch).foods).toEqual([]);
    expect(meal(MealType.Dinner).foods.map(f => f.id)).toEqual([1]);
  });

  it('apaga o alimento quando era a última refeição dele', () => {
    component.confirmRemove(egg, MealType.Breakfast);

    const req = http.expectOne(`${foodsUrl}/2`);
    expect(req.request.method).toBe('DELETE');
    req.flush(null);

    expect(component.foods().map(f => f.id)).toEqual([1, 3]);
  });

  function hintText(): string | undefined {
    return (fixture.nativeElement as HTMLElement).querySelector('.daily-goal-hint')?.textContent!.replace(/\s+/g, ' ').trim();
  }

  it('sem as quatro refeições pede o resto e mostra a soma parcial', () => {
    expect(hintText()).toBe('Defina o limite das 4 refeições para definir o limite diário - 600 kcal.');
  });

  it('sem nenhuma refeição com limite não mostra soma', () => {
    fixture.componentRef.setInput('goals', { ...component.goals(), meals: [] });
    fixture.detectChanges();
    expect(hintText()).toBe('Defina o limite das 4 refeições para definir o limite diário.');
  });

  it('com as quatro refeições mostra o limite do dia vindo do backend', () => {
    fixture.componentRef.setInput('goals', { ...component.goals(), dailyCalories: 2000 });
    fixture.detectChanges();

    expect((fixture.nativeElement as HTMLElement).querySelector('.daily-goal')!.textContent!.trim())
      .toBe('Limite de calorias: 2000 kcal por dia');
    expect((fixture.nativeElement as HTMLElement).querySelector('.daily-goal-hint')).toBeNull();
  });

  it('salva o limite da refeição mandando o objeto inteiro', () => {
    dialogResult = { calories: 450 };
    component.openMealGoalDialog(new MouseEvent('click'), meal(MealType.Breakfast));

    const req = http.expectOne(`${environment.apiBaseUrl}/nutritionist/patients/7/goals`);
    expect(req.request.method).toBe('PUT');
    expect(req.request.body.meals).toEqual([
      { mealType: MealType.Breakfast, calories: 450 },
      { mealType: MealType.Lunch, calories: 600 },
    ]);
    req.flush({ ...req.request.body });

    expect(meal(MealType.Breakfast).target).toBe(450);
  });

  function noteButtons(): HTMLButtonElement[] {
    return Array.from((fixture.nativeElement as HTMLElement).querySelectorAll<HTMLButtonElement>('.note-button'));
  }

  it('traz a anotação de cada refeição e destaca o botão de quem tem', () => {
    expect(meal(MealType.Dinner).notes).toBe('Legumes à vontade');
    expect(meal(MealType.Lunch).notes).toBeNull();
    expect(noteButtons().map(b => b.classList.contains('has-note'))).toEqual([false, false, false, true]);
  });

  it('salva a anotação só da refeição do card', () => {
    dialogResult = { notes: '100g de proteína;\n60g de arroz' };
    component.openMealNoteDialog(new MouseEvent('click'), meal(MealType.Lunch));

    const req = http.expectOne(`${notesUrl}/${MealType.Lunch}`);
    expect(req.request.method).toBe('PUT');
    expect(req.request.body).toEqual({ notes: '100g de proteína;\n60g de arroz' });
    req.flush({ mealType: MealType.Lunch, notes: '100g de proteína;\n60g de arroz' });

    expect(meal(MealType.Lunch).notes).toBe('100g de proteína;\n60g de arroz');
    expect(meal(MealType.Dinner).notes).toBe('Legumes à vontade');
  });

  it('remove a anotação quando a dialog volta texto vazio', () => {
    dialogResult = { notes: '' };
    component.openMealNoteDialog(new MouseEvent('click'), meal(MealType.Dinner));

    const req = http.expectOne(`${notesUrl}/${MealType.Dinner}`);
    expect(req.request.body).toEqual({ notes: '' });
    req.flush({ mealType: MealType.Dinner, notes: '' });

    expect(meal(MealType.Dinner).notes).toBeNull();
    expect(component.mealNotes()).toEqual([]);
  });

  it('não salva a anotação se o nutricionista cancelar', () => {
    dialogResult = undefined;
    component.openMealNoteDialog(new MouseEvent('click'), meal(MealType.Lunch));
    http.expectNone(`${notesUrl}/${MealType.Lunch}`);
  });

  it('não faz nada se o nutricionista cancelar', () => {
    dialogResult = false;
    component.confirmRemove(egg, MealType.Breakfast);
    http.expectNone(`${foodsUrl}/2`);
  });
});
