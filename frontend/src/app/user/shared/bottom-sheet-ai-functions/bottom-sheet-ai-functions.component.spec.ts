import { ComponentFixture, TestBed } from '@angular/core/testing';

import { BottomSheetAiFunctionsComponent } from './bottom-sheet-ai-functions.component';

describe('BottomSheetAiFunctionsComponent', () => {
  let component: BottomSheetAiFunctionsComponent;
  let fixture: ComponentFixture<BottomSheetAiFunctionsComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [BottomSheetAiFunctionsComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(BottomSheetAiFunctionsComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
