import { ComponentFixture, TestBed } from '@angular/core/testing';

import { MealCardComponent } from './meal-card.component';
import { MealType } from '../meal-type';

describe('MealCardComponent', () => {
  let fixture: ComponentFixture<MealCardComponent>;

  function caloriesText(): string {
    return (fixture.nativeElement as HTMLElement).querySelector('.meal-calories')!.textContent!.trim();
  }

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MealCardComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(MealCardComponent);
    fixture.componentRef.setInput('type', MealType.Lunch);
    fixture.componentRef.setInput('label', 'Almoço');
    fixture.componentRef.setInput('calories', 320);
  });

  it('mostra só as kcal quando não há meta', () => {
    fixture.detectChanges();
    expect(caloriesText()).toBe('320 kcal');
  });

  it('mostra kcal e limite quando o limite existe', () => {
    fixture.componentRef.setInput('targetCalories', 600);
    fixture.detectChanges();
    expect(caloriesText()).toBe('320 / 600 kcal');
  });

  it('sem calories mostra só a meta', () => {
    fixture.componentRef.setInput('calories', null);
    fixture.componentRef.setInput('targetCalories', 700);
    fixture.detectChanges();
    expect(caloriesText()).toBe('700 kcal por dia');
  });

  it('sem calories e sem meta não mostra nada', () => {
    fixture.componentRef.setInput('calories', null);
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).querySelector('.meal-calories')).toBeNull();
  });

  function isOverLimit(calories: number, target: number): boolean {
    fixture.componentRef.setInput('calories', calories);
    fixture.componentRef.setInput('targetCalories', target);
    fixture.detectChanges();
    const marked = (fixture.nativeElement as HTMLElement).querySelector('.meal-calories')!.classList.contains('over-limit');
    expect(marked).toBe(fixture.componentInstance.overLimit());
    return marked;
  }

  it('fica vermelho só mais de 50 kcal acima do limite', () => {
    expect(isOverLimit(650, 600)).toBeFalse();
    expect(isOverLimit(651, 600)).toBeTrue();
  });

  it('abaixo do limite fica sem cor', () => {
    expect(isOverLimit(0, 600)).toBeFalse();
    expect(isOverLimit(400, 600)).toBeFalse();
  });
});
