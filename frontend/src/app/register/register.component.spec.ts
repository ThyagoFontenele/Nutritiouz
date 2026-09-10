import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, provideRouter, Router } from '@angular/router';

import { environment } from '../../environments/environment';
import { AppContext } from '../app-context';
import { UserActivityLevel, UserDietType, UserGenderType, UserGoal } from '../user/user';
import { RegisterComponent } from './register.component';

describe('RegisterComponent', () => {
  let http: HttpTestingController;
  let navigate: jasmine.Spy;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [RegisterComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
      ],
    }).compileComponents();

    // Na aplicação o SessionInfoService preenche o AppContext antes de qualquer
    // rota ativar; no teste isso é feito à mão.
    TestBed.inject(AppContext).today = new Date(2026, 0, 15);

    http = TestBed.inject(HttpTestingController);
    navigate = spyOn(TestBed.inject(Router), 'navigate').and.returnValue(Promise.resolve(true));
  });

  afterEach(() => {
    http.verify();
  });

  /**
   * `patientOfNutritionist` vem do `data` da rota: é o único sinal que separa o
   * auto-cadastro do cadastro feito pelo nutricionista.
   */
  function createComponent(patientOfNutritionist = false): RegisterComponent {
    TestBed.inject(ActivatedRoute).snapshot.data = { patientOfNutritionist };

    const fixture: ComponentFixture<RegisterComponent> = TestBed.createComponent(RegisterComponent);
    fixture.detectChanges();

    return fixture.componentInstance;
  }

  function fillForm(component: RegisterComponent): void {
    component.userInfoForm.setValue({
      name: 'Ana Paciente',
      height: 165,
      weight: 60,
      gender: UserGenderType.Female,
      birthDate: new Date(1995, 0, 20),
    });
    component.userPreferencesForm.setValue({
      activityLevel: UserActivityLevel.ModerateActivity,
      goal: UserGoal.MaintainWeight,
      caloriesBurned: 2000,
      dietType: UserDietType.Traditional,
      allergies: null,
    });
    component.userLoginForm.setValue({
      email: 'ana@nutritiouz.test',
      password: '123456',
      confirmPassword: '123456',
    });
  }

  it('should create', () => {
    expect(createComponent()).toBeTruthy();
  });

  it('registra no endpoint público quando o próprio usuário se cadastra', () => {
    const component = createComponent();
    expect(component.registeringPatient).toBeFalse();

    fillForm(component);
    component.register();

    const request = http.expectOne(`${environment.apiBaseUrl}/user`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body.email).toBe('ana@nutritiouz.test');

    request.flush(null);

    expect(navigate).toHaveBeenCalledWith(['../']);
  });

  it('registra no endpoint do nutricionista, que já cria o vínculo', () => {
    const component = createComponent(true);
    expect(component.registeringPatient).toBeTrue();

    fillForm(component);
    component.register();

    http.expectNone(`${environment.apiBaseUrl}/user`);

    const request = http.expectOne(`${environment.apiBaseUrl}/nutritionist/patients`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body.name).toBe('Ana Paciente');

    request.flush({ id: 7, name: 'Ana Paciente', email: 'ana@nutritiouz.test' });

    expect(navigate).toHaveBeenCalledWith(['/nutritionist/patients']);
  });
});
