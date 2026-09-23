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
      foods: [
        { name: 'Arroz branco', weight: 150, calories: 190, protein: 4, carbs: 42, fats: 0 },
        { name: 'Feijão carioca', weight: 100, calories: 76, protein: 5, carbs: 14, fats: 1 },
      ],
      explanation: 'Arroz e feijão.',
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
