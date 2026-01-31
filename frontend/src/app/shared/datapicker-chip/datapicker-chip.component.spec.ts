import { ComponentFixture, TestBed } from '@angular/core/testing';

import { DatapickerChipComponent } from './datapicker-chip.component';

describe('SelectDayChipComponent', () => {
  let component: DatapickerChipComponent;
  let fixture: ComponentFixture<DatapickerChipComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DatapickerChipComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(DatapickerChipComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
