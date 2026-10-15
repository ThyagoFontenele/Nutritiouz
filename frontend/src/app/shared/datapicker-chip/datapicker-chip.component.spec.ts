import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideNativeDateAdapter } from '@angular/material/core';

import { AppContext } from '../../app-context';
import { DatapickerChipComponent } from './datapicker-chip.component';

describe('SelectDayChipComponent', () => {
  let component: DatapickerChipComponent;
  let fixture: ComponentFixture<DatapickerChipComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DatapickerChipComponent],
      providers: [provideNativeDateAdapter()],
    })
    .compileComponents();

    // O chip parte da data de hoje da sessão.
    TestBed.inject(AppContext).today = new Date('2026-09-27T12:00:00Z');

    fixture = TestBed.createComponent(DatapickerChipComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
