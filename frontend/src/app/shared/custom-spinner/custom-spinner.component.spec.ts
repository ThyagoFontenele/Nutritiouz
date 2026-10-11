import { ComponentFixture, TestBed } from '@angular/core/testing';

import { CustomSpinnerComponent } from './custom-spinner.component';

describe('CustomSpinnerComponent', () => {
  let component: CustomSpinnerComponent;
  let fixture: ComponentFixture<CustomSpinnerComponent>;

  function render(value: number, max: number): void {
    fixture.componentRef.setInput('value', value);
    fixture.componentRef.setInput('max', max);
    fixture.detectChanges();
  }

  function overflowCircle(): Element | null {
    return (fixture.nativeElement as HTMLElement).querySelector('.spinner-overflow');
  }

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [CustomSpinnerComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(CustomSpinnerComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('abaixo da meta não desenha o arco de excesso', () => {
    render(1500, 2000);

    expect(component.percentage()).toBe(75);
    expect(component.overflowPercentage()).toBe(0);
    expect(overflowCircle()).toBeNull();
  });

  it('acima da meta completa o anel e desenha o excesso a partir do topo', () => {
    render(2500, 2000);

    expect(component.percentage()).toBe(100);
    expect(component.overflowPercentage()).toBe(25);
    expect(overflowCircle()).not.toBeNull();
    expect(component.overflowDashoffset()).toBeCloseTo(component.circumference() * 0.75, 5);
  });

  it('o excesso para em 100% a partir do dobro da meta', () => {
    render(5000, 2000);

    expect(component.overflowPercentage()).toBe(100);
    expect(component.overflowDashoffset()).toBeCloseTo(0, 5);
  });

  it('sem meta não gera NaN nem arco de excesso', () => {
    render(1200, 0);

    expect(component.percentage()).toBe(0);
    expect(component.overflowPercentage()).toBe(0);
    expect(component.strokeDashoffset()).toBe(component.circumference());
    expect(overflowCircle()).toBeNull();
  });
});
