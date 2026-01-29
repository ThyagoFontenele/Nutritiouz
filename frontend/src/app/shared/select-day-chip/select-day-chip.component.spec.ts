import { ComponentFixture, TestBed } from '@angular/core/testing';

import { SelectDayChipComponent } from './select-day-chip.component';

describe('SelectDayChipComponent', () => {
  let component: SelectDayChipComponent;
  let fixture: ComponentFixture<SelectDayChipComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SelectDayChipComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(SelectDayChipComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
