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

  it('mostra kcal e meta quando a meta existe', () => {
    fixture.componentRef.setInput('targetCalories', 600);
    fixture.detectChanges();
    expect(caloriesText()).toBe('320 / 600 kcal');
    expect(fixture.componentInstance.overTarget()).toBeFalse();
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

  it('marca quando passa da meta', () => {
    fixture.componentRef.setInput('targetCalories', 300);
    fixture.detectChanges();
    expect(fixture.componentInstance.overTarget()).toBeTrue();
    expect((fixture.nativeElement as HTMLElement).querySelector('.over-target')).not.toBeNull();
  });
});
