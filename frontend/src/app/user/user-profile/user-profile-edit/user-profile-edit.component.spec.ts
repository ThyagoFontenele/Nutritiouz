import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { environment } from '../../../../environments/environment';
import { AppContext } from '../../../app-context';
import { User, UserActivityLevel, UserDietType, UserGenderType, UserGoal } from '../../user';
import { WeightHistory } from '../../weight-history';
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

  function respondHistory(history: WeightHistory): void {
    http.expectOne(`${environment.apiBaseUrl}/user/weight-history`).flush(history);
    fixture.detectChanges();
  }

  function weightHint(): string {
    return (fixture.nativeElement as HTMLElement).querySelector('.weight-hint')?.textContent?.trim() ?? '';
  }

  it('o peso fica desabilitado enquanto a trava semanal é consultada', () => {
    expect(component.userInfoForm.controls.weight.disabled).toBeTrue();
    http.expectOne(`${environment.apiBaseUrl}/user/weight-history`);
  });

  it('libera o peso quando não há trava', () => {
    respondHistory({ entries: [], nextChangeAt: null });

    expect(component.userInfoForm.controls.weight.enabled).toBeTrue();
    expect(weightHint()).toBe('Pode ser alterado 1x por semana');
  });

  it('mantém o peso travado e mostra quando libera de novo', () => {
    respondHistory({ entries: [], nextChangeAt: '2026-10-10T15:00:00Z' });

    expect(component.userInfoForm.controls.weight.disabled).toBeTrue();
    expect(component.weightLock()).toBe('locked');
    expect(weightHint()).toBe('Nova alteração em 10/10/2026');
  });

  it('com o peso travado o formulário continua válido e o save manda o peso atual', () => {
    respondHistory({ entries: [], nextChangeAt: '2026-10-10T15:00:00Z' });

    expect(component.isFormValid()).toBeTrue();

    component.save();

    const req = http.expectOne(`${environment.apiBaseUrl}/user`);
    expect(req.request.method).toBe('PUT');
    expect((req.request.body as User).weight).toBe(82);
    req.flush(user);
  });

  it('se a consulta da trava falhar, libera o campo e deixa o backend decidir', () => {
    http.expectOne(`${environment.apiBaseUrl}/user/weight-history`)
      .flush('erro', { status: 500, statusText: 'Server Error' });
    fixture.detectChanges();

    expect(component.userInfoForm.controls.weight.enabled).toBeTrue();
  });
});
