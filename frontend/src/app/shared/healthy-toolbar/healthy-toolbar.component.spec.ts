import { ComponentFixture, TestBed } from '@angular/core/testing';

import { HealthyToolbarComponent } from './healthy-toolbar.component';

describe('HealthyToolbarComponent', () => {
  let component: HealthyToolbarComponent;
  let fixture: ComponentFixture<HealthyToolbarComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [HealthyToolbarComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(HealthyToolbarComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
