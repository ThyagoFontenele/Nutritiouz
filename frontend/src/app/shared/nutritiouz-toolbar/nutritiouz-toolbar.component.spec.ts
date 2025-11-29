import { ComponentFixture, TestBed } from '@angular/core/testing';

import { NutritiouzToolbarComponent } from './nutritiouz-toolbar.component';

describe('NutritiouzToolbarComponent', () => {
  let component: NutritiouzToolbarComponent;
  let fixture: ComponentFixture<NutritiouzToolbarComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [NutritiouzToolbarComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(NutritiouzToolbarComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
