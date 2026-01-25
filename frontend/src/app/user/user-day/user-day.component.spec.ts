import { ComponentFixture, TestBed } from '@angular/core/testing';

import { UserDayComponent } from './user-day.component';

describe('UserDayComponent', () => {
  let component: UserDayComponent;
  let fixture: ComponentFixture<UserDayComponent>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [UserDayComponent]
    })
    .compileComponents();

    fixture = TestBed.createComponent(UserDayComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });
});
