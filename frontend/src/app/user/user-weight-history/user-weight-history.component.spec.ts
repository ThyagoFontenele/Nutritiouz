import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialog, MatDialogRef } from '@angular/material/dialog';
import { provideRouter } from '@angular/router';
import { Subject } from 'rxjs';

import { environment } from '../../../environments/environment';
import { AppContext } from '../../app-context';
import { User, UserGoal } from '../user';
import { WeightEntrySource, WeightHistory } from '../weight-history';
import { UserWeightHistoryComponent } from './user-weight-history.component';
import { WeightUpdateDialogComponent } from './weight-update-dialog/weight-update-dialog.component';

describe('UserWeightHistoryComponent', () => {
  let component: UserWeightHistoryComponent;
  let fixture: ComponentFixture<UserWeightHistoryComponent>;
  let http: HttpTestingController;
  let app: AppContext;

  const history: WeightHistory = {
    entries: [
      { id: 1, weight: 86, source: WeightEntrySource.Initial, createdAt: '2026-08-12T12:00:00Z' },
      { id: 2, weight: 85.4, source: WeightEntrySource.PatientUpdate, createdAt: '2026-08-19T12:00:00Z' },
      { id: 3, weight: 84.9, source: WeightEntrySource.PatientUpdate, createdAt: '2026-08-26T12:00:00Z' },
    ],
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [UserWeightHistoryComponent],
      providers: [provideHttpClient(), provideHttpClientTesting(), provideRouter([])],
    })
    .compileComponents();

    app = TestBed.inject(AppContext);
    app.today = new Date('2026-10-07T12:00:00Z');
    app.user = { weight: 84.9, goal: UserGoal.LoseWeight } as User;

    http = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(UserWeightHistoryComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
  });

  function respond(response: WeightHistory): void {
    http.expectOne(`${environment.apiBaseUrl}/user/weight-history`).flush(response);
    fixture.detectChanges();
  }

  function element(): HTMLElement {
    return fixture.nativeElement as HTMLElement;
  }

  it('calcula peso atual, inicial e a variação desde o início', () => {
    respond(history);

    expect(component.currentWeight()).toBe(84.9);
    expect(component.firstEntry()?.weight).toBe(86);
    expect(component.variation()).toBe(-1.1);
  });

  it('perder peso com meta de perder fica verde', () => {
    respond(history);

    expect(component.variationTrend()).toBe('positive');
    expect(element().querySelector('.variation-card')?.classList).toContain('kpi-positive');
  });

  it('perder peso com meta de ganhar fica vermelho', () => {
    // A meta é lida da sessão quando os registros chegam.
    app.user = { weight: 84.9, goal: UserGoal.GainWeight } as User;
    respond(history);

    expect(component.variationTrend()).toBe('negative');
    expect(element().querySelector('.variation-card')?.classList).toContain('kpi-negative');
  });

  it('com meta de manter peso a variação fica neutra', () => {
    app.user = { weight: 84.9, goal: UserGoal.MaintainWeight } as User;
    respond(history);

    expect(component.variationTrend()).toBe('neutral');
  });

  it('o gráfico tem um ponto por registro, em ordem cronológica', () => {
    respond(history);

    const points = component.chartData().datasets[0].data as { x: number; y: number }[];
    expect(points.map(p => p.y)).toEqual([86, 85.4, 84.9]);
    expect(points[0].x).toBeLessThan(points[1].x);
    expect(element().querySelector('canvas')).not.toBeNull();
  });

  it('a lista mostra o mais recente primeiro, com a variação para o anterior', () => {
    respond(history);

    expect(component.rows().map(r => r.entry.id)).toEqual([3, 2, 1]);
    expect(component.rows().map(r => r.delta)).toEqual([-0.5, -0.6, null]);
    expect(element().querySelectorAll('.entry-row').length).toBe(3);
    expect(element().querySelector('.entry-delta')?.textContent?.trim()).toBe('-0,5 kg');
  });

  it('só com o peso inicial mostra o convite para registrar em vez do gráfico', () => {
    respond({ entries: [history.entries[0]] });

    expect(component.hasUpdates()).toBeFalse();
    expect(element().querySelector('.empty-state')).not.toBeNull();
    expect(element().querySelector('canvas')).toBeNull();
  });

  it('Atualizar peso abre a dialog e recarrega o histórico quando ela salva', () => {
    respond(history);
    const dialog = TestBed.inject(MatDialog);
    const afterClosed = new Subject<User | undefined>();
    const open = spyOn(dialog, 'open').and.returnValue({ afterClosed: () => afterClosed } as unknown as MatDialogRef<unknown, User>);

    element().querySelector<HTMLButtonElement>('.update-button')?.click();
    expect(open).toHaveBeenCalledWith(WeightUpdateDialogComponent, jasmine.any(Object));

    afterClosed.next({ weight: 84.2 } as User);
    respond({ entries: [...history.entries, { id: 4, weight: 84.2, source: WeightEntrySource.PatientUpdate, createdAt: '2026-09-02T12:00:00Z' }] });

    expect(component.currentWeight()).toBe(84.2);
  });

  it('cancelar a dialog não recarrega o histórico', () => {
    respond(history);
    const dialog = TestBed.inject(MatDialog);
    const afterClosed = new Subject<User | undefined>();
    spyOn(dialog, 'open').and.returnValue({ afterClosed: () => afterClosed } as unknown as MatDialogRef<unknown, User>);

    component.openUpdateDialog();
    afterClosed.next(undefined);

    http.expectNone(`${environment.apiBaseUrl}/user/weight-history`);
  });
});
