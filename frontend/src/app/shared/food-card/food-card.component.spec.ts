import { ComponentFixture, TestBed } from '@angular/core/testing';

import { FoodCardComponent } from './food-card.component';

describe('FoodCardComponent', () => {
  let component: FoodCardComponent;
  let fixture: ComponentFixture<FoodCardComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [FoodCardComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(FoodCardComponent);
    component = fixture.componentInstance;
    fixture.componentRef.setInput('food', {
      name: 'Arroz',
      weight: 100,
      calories: 130,
      protein: 2.7,
      carbs: 28,
      fats: 0.3,
    });
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
