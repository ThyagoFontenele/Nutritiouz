import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { environment } from '../../environments/environment';
import { UserService } from './user.service';
import { WeightEntrySource, WeightHistory } from './weight-history';

describe('UserService', () => {
  let service: UserService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UserService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    http.verify();
  });

  it('getWeightHistory busca o histórico de peso do usuário logado', () => {
    const response: WeightHistory = {
      entries: [{ id: 1, weight: 80.5, source: WeightEntrySource.Initial, createdAt: '2026-10-01T12:00:00Z' }],
    };

    let result: WeightHistory | undefined;
    service.getWeightHistory().subscribe(r => (result = r));

    const req = http.expectOne(`${environment.apiBaseUrl}/user/weight-history`);
    expect(req.request.method).toBe('GET');
    req.flush(response);

    expect(result).toEqual(response);
  });

  it('updateWeight envia só o peso e a meta recalculada', () => {
    service.updateWeight({ weight: 81.5, caloriesBurned: 2150 }).subscribe();

    const req = http.expectOne(`${environment.apiBaseUrl}/user/weight`);
    expect(req.request.method).toBe('PUT');
    expect(req.request.body).toEqual({ weight: 81.5, caloriesBurned: 2150 });
    req.flush({ weight: 81.5, caloriesBurned: 2150 });
  });
});
