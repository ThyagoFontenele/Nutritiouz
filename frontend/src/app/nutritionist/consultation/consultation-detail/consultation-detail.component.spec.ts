import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideNativeDateAdapter } from '@angular/material/core';
import { MatDialog } from '@angular/material/dialog';
import { ActivatedRoute, provideRouter, Router } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { of } from 'rxjs';

import { AppContext } from '../../../app-context';
import { routes } from '../../../app.routes';
import { environment } from '../../../../environments/environment';
import { Consultation, ConsultationStatus } from '../consultation.model';
import { ConsultationDetailComponent } from './consultation-detail.component';

describe('ConsultationDetailComponent', () => {
  const patientId = 7;
  const consultationsUrl = `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/consultations`;

  let http: HttpTestingController;
  let navigate: jasmine.Spy;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ConsultationDetailComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideNativeDateAdapter(),
        provideRouter([]),
      ],
    }).compileComponents();

    http = TestBed.inject(HttpTestingController);
    navigate = spyOn(TestBed.inject(Router), 'navigate').and.returnValue(Promise.resolve(true));
  });

  afterEach(() => {
    http.verify();
  });

  function consultationResponse(overrides: Partial<Consultation> = {}): Consultation {
    return {
      id: 12,
      nutritionistId: 1,
      patientId,
      status: ConsultationStatus.InProgress,
      title: 'Retorno mensal',
      notes: '',
      observations: '',
      nextSteps: '',
      weight: 70,
      measurements: '',
      aiSummary: '',
      consultationDate: '2026-09-10T00:00:00Z',
      createdAt: '2026-09-10T00:00:00Z',
      ...overrides,
    };
  }

  /** `consultationId` é o parâmetro de rota: `new` abre o formulário em branco. */
  function createComponent(consultationId: string): ComponentFixture<ConsultationDetailComponent> {
    TestBed.inject(ActivatedRoute).snapshot.params = { id: String(patientId), consultationId };

    const fixture = TestBed.createComponent(ConsultationDetailComponent);
    fixture.detectChanges();

    return fixture;
  }

  function createNewConsultation(): ConsultationDetailComponent {
    const component = createComponent('new').componentInstance;
    component.form.controls.title.setValue('Retorno mensal');
    component.form.markAsDirty();

    return component;
  }

  it('should create', () => {
    expect(createComponent('new').componentInstance).toBeTruthy();
  });

  it('volta para o histórico depois de criar a consulta', () => {
    const component = createNewConsultation();

    component.save();

    const request = http.expectOne(consultationsUrl);
    expect(request.request.method).toBe('POST');
    request.flush(consultationResponse());

    expect(navigate).toHaveBeenCalledWith(['/nutritionist/patients', patientId, 'consultations'], { replaceUrl: true });
    // Sem o pristine o unsavedChangesGuard barraria essa própria navegação.
    expect(component.hasUnsavedChanges()).toBeFalse();
  });

  it('não dispara um segundo POST enquanto a criação está em andamento', () => {
    const component = createNewConsultation();

    component.save();
    component.save();

    // O duplo clique não pode virar duas consultas.
    const requests = http.match(consultationsUrl);
    expect(requests.length).toBe(1);
    requests[0].flush(consultationResponse());
  });

  it('não recria a consulta se a tela continuar aberta após a criação', () => {
    const component = createNewConsultation();

    component.save();
    http.expectOne(consultationsUrl).flush(consultationResponse({ id: 12 }));

    // Cenário do bug: navegação lenta ou cancelada com a tela ainda montada —
    // o salvar seguinte tem de editar a consulta criada, não criar outra.
    component.form.controls.notes.setValue('Complemento');
    component.save();

    const request = http.expectOne(`${consultationsUrl}/12`);
    expect(request.request.method).toBe('PUT');
    request.flush(consultationResponse({ id: 12, notes: 'Complemento' }));
  });

  it('mantém a tela e limpa o rascunho ao salvar uma consulta existente', () => {
    const component = createComponent('12').componentInstance;
    http.expectOne(`${consultationsUrl}/12`).flush(consultationResponse());

    component.form.controls.notes.setValue('Paciente relatou melhora');
    component.form.markAsDirty();
    component.save();

    const request = http.expectOne(`${consultationsUrl}/12`);
    expect(request.request.method).toBe('PUT');
    request.flush(consultationResponse({ notes: 'Paciente relatou melhora' }));

    expect(navigate).not.toHaveBeenCalled();
    expect(component.hasUnsavedChanges()).toBeFalse();
  });

  it('sinaliza rascunho não salvo enquanto o formulário estiver sujo', () => {
    const component = createComponent('new').componentInstance;
    expect(component.hasUnsavedChanges()).toBeFalse();

    component.form.controls.notes.setValue('Anotações do atendimento');
    component.form.markAsDirty();

    expect(component.hasUnsavedChanges()).toBeTrue();
  });

  it('não bloqueia a saída de uma consulta finalizada', () => {
    const component = createComponent('12').componentInstance;
    http.expectOne(`${consultationsUrl}/12`).flush(consultationResponse({ status: ConsultationStatus.Finished }));

    component.form.markAsDirty();

    expect(component.hasUnsavedChanges()).toBeFalse();
  });

  it('segura o reload do navegador quando há rascunho', () => {
    const component = createComponent('new').componentInstance;
    const event = new Event('beforeunload', { cancelable: true });

    component.onBeforeUnload(event);
    expect(event.defaultPrevented).toBeFalse();

    component.form.controls.title.setValue('Retorno mensal');
    component.form.markAsDirty();
    component.onBeforeUnload(event);

    expect(event.defaultPrevented).toBeTrue();
  });
});

/**
 * Usa a tabela de rotas real: garante que o `canDeactivate` está de fato
 * pendurado na rota da consulta, e não só implementado no componente.
 */
describe('ConsultationDetailComponent (saída da rota)', () => {
  const detailUrl = '/nutritionist/patients/7/consultations/new';
  const historyUrl = '/nutritionist/patients/7/consultations';

  const dialog = { open: jasmine.createSpy('open') };

  let router: Router;
  let harness: RouterTestingHarness;
  let component: ConsultationDetailComponent;

  beforeEach(async () => {
    dialog.open.calls.reset();
    dialog.open.and.returnValue({ afterClosed: () => of(false) });

    await TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideNativeDateAdapter(),
        provideRouter(routes),
        { provide: MatDialog, useValue: dialog },
      ],
    }).compileComponents();

    // O nutritionistGuard protege a rota; na aplicação o SessionInfoService
    // preenche o AppContext antes de qualquer ativação.
    TestBed.inject(AppContext).setSessionInfo({ role: 'nutritionist', nutritionist: { id: 1 }, today: new Date(2026, 8, 10) });

    router = TestBed.inject(Router);
    harness = await RouterTestingHarness.create();
    component = await harness.navigateByUrl(detailUrl, ConsultationDetailComponent);
  });

  it('sai sem perguntar nada quando não há rascunho', async () => {
    expect(await router.navigateByUrl(historyUrl)).toBeTrue();
    expect(dialog.open).not.toHaveBeenCalled();

    TestBed.inject(HttpTestingController).match(() => true).forEach(request => request.flush([]));
  });

  it('não deixa a rota trocar enquanto o rascunho não for descartado', async () => {
    component.form.controls.notes.setValue('Anotações do atendimento');
    component.form.markAsDirty();

    expect(await router.navigateByUrl(historyUrl)).toBeFalse();
    expect(dialog.open).toHaveBeenCalled();
    expect(router.url).toBe(detailUrl);
  });
});
