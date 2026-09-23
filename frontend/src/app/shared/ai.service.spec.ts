import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { environment } from '../../environments/environment';
import { AiService, FoodPhotoResponse } from './ai.service';

describe('AiService', () => {
  let service: AiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(AiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    http.verify();
  });

  it('analyzeFoodPhoto envia a imagem como multipart no campo "image"', () => {
    const image = new Blob(['fake'], { type: 'image/jpeg' });
    const response: FoodPhotoResponse = {
      name: 'Arroz, feijão e frango',
      weight: 370,
      calories: 520,
      protein: 38,
      carbs: 60,
      fats: 12,
      explanation: 'Arroz ~150g, feijão ~100g e frango ~120g.',
    };

    let result: FoodPhotoResponse | undefined;
    service.analyzeFoodPhoto(image).subscribe(r => (result = r));

    const req = http.expectOne(`${environment.apiBaseUrl}/ai/food/photo`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body instanceof FormData).toBeTrue();
    expect((req.request.body as FormData).get('image')).toBeInstanceOf(Blob);

    req.flush(response);
    expect(result).toEqual(response);
  });
});
