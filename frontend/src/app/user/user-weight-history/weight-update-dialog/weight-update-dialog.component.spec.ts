import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialogRef } from '@angular/material/dialog';

import { environment } from '../../../../environments/environment';
import { AppContext } from '../../../app-context';
import { User, UserActivityLevel, UserGenderType, UserGoal } from '../../user';
import { WeightUpdateDialogComponent } from './weight-update-dialog.component';

describe('WeightUpdateDialogComponent', () => {
  let component: WeightUpdateDialogComponent;
  let fixture: ComponentFixture<WeightUpdateDialogComponent>;
  let http: HttpTestingController;
  let app: AppContext;
  let dialogRef: jasmine.SpyObj<MatDialogRef<WeightUpdateDialogComponent, User>>;

  const user: User = {
    id: 1,
    weight: 82,
    height: 178,
    gender: UserGenderType.Male,
    birthDate: new Date('1994-05-12T00:00:00Z'),
    activityLevel: UserActivityLevel.ModerateActivity,
    goal: UserGoal.LoseWeight,
    caloriesBurned: 2200,
  };

  beforeEach(async () => {
    dialogRef = jasmine.createSpyObj<MatDialogRef<WeightUpdateDialogComponent, User>>('MatDialogRef', ['close']);

    await TestBed.configureTestingModule({
      imports: [WeightUpdateDialogComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: dialogRef },
      ],
    })
    .compileComponents();

    app = TestBed.inject(AppContext);
    app.user = { ...user };

    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(WeightUpdateDialogComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
  });

  it('começa com o peso atual e só deixa salvar um peso diferente', () => {
    expect(component.weight.value).toBe(82);
    expect(component.canSave()).toBeFalse();

    component.weight.setValue(81.5);

    expect(component.canSave()).toBeTrue();
  });

  it('não deixa salvar peso fora da faixa', () => {
    component.weight.setValue(0);
    expect(component.canSave()).toBeFalse();

    component.weight.setValue(null);
    expect(component.canSave()).toBeFalse();
  });

  it('recalcula a meta calórica com o novo peso', () => {
    component.weight.setValue(82);
    const goalAt82 = component.newGoal();

    component.weight.setValue(72);
    fixture.detectChanges();

    // Mifflin-St Jeor: 10 kcal por kg, vezes 1,35 na atividade moderada.
    expect(goalAt82 - component.newGoal()).toBe(135);
    expect(component.goalChanged()).toBeTrue();
    expect((fixture.nativeElement as HTMLElement).querySelector('.goal-change')).not.toBeNull();
  });

  it('salva peso e meta, atualiza a sessão e fecha com o usuário', () => {
    component.weight.setValue(81.5);
    const goal = component.newGoal();

    component.save();

    const req = http.expectOne(`${environment.apiBaseUrl}/user/weight`);
    expect(req.request.method).toBe('PUT');
    expect(req.request.body).toEqual({ weight: 81.5, caloriesBurned: goal });

    const updated: User = { ...user, weight: 81.5, caloriesBurned: goal };
    req.flush(updated);

    expect(app.user?.weight).toBe(81.5);
    expect(dialogRef.close).toHaveBeenCalledWith(updated);
  });

  it('em erro continua aberto para tentar de novo', () => {
    component.weight.setValue(81.5);
    component.save();

    http.expectOne(`${environment.apiBaseUrl}/user/weight`)
      .flush('erro', { status: 500, statusText: 'Server Error' });

    expect(dialogRef.close).not.toHaveBeenCalled();
    expect(component.saving()).toBeFalse();
  });
});
