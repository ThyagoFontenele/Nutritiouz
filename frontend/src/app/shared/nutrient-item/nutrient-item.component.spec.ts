import { ComponentFixture, TestBed } from '@angular/core/testing';

import { NutrientItemComponent } from './nutrient-item.component';

describe('NutrientItemComponent', () => {
  let fixture: ComponentFixture<NutrientItemComponent>;

  function amountText(): string {
    return (fixture.nativeElement as HTMLElement).querySelector('.nutrient')!.textContent!.replace(/\s+/g, ' ').trim();
  }

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [NutrientItemComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(NutrientItemComponent);
    fixture.componentRef.setInput('type', 'protein');
    fixture.componentRef.setInput('value', 42.4);
  });

  it('mostra só o total quando não há meta', () => {
    fixture.detectChanges();
    expect(amountText()).toBe('42g');
  });

  it('mostra total e meta quando a meta existe', () => {
    fixture.componentRef.setInput('goal', 120);
    fixture.detectChanges();
    expect(amountText()).toBe('42g / 120g');
  });
});
