import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { environment } from '../../../../environments/environment';
import { AppContext } from '../../../app-context';
import { User, UserActivityLevel, UserDietType, UserGenderType, UserGoal } from '../../user';
import { UserProfileEditComponent } from './user-profile-edit.component';

describe('UserProfileEditComponent', () => {
  let component: UserProfileEditComponent;
  let fixture: ComponentFixture<UserProfileEditComponent>;
  let http: HttpTestingController;

  const user: User = {
    id: 1,
    name: 'João',
    email: 'joao@demo.com',
    height: 178,
    weight: 82,
    gender: UserGenderType.Male,
    birthDate: new Date('1994-05-12T00:00:00Z'),
    activityLevel: UserActivityLevel.ModerateActivity,
    goal: UserGoal.LoseWeight,
    caloriesBurned: 2200,
    dietType: UserDietType.Traditional,
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [UserProfileEditComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        // O save volta para /profile; a rota precisa existir para a navegação não rejeitar.
        provideRouter([{ path: 'profile', children: [] }]),
      ],
    })
    .compileComponents();

    const app = TestBed.inject(AppContext);
    app.today = new Date('2026-10-07T12:00:00Z');
    app.user = user;

    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(UserProfileEditComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
  });

  it('o peso fica sempre editável', () => {
    expect(component.userInfoForm.controls.weight.enabled).toBeTrue();
  });

  it('salva o peso decimal digitado', () => {
    component.userInfoForm.controls.weight.setValue(81.5);

    component.save();

    const req = http.expectOne(`${environment.apiBaseUrl}/user`);
    expect(req.request.method).toBe('PUT');
    expect((req.request.body as User).weight).toBe(81.5);
    req.flush({ ...user, weight: 81.5 });
  });
});
