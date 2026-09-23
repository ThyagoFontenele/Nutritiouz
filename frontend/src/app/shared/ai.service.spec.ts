import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { environment } from '../../environments/environment';
import { AiService, FoodPhotoResponse, FoodVoiceResponse } from './ai.service';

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

  it('analyzeFoodVoice envia o áudio como multipart no campo "audio", com a extensão', () => {
    const audio = new Blob(['fake'], { type: 'audio/webm' });
    const response: FoodVoiceResponse = {
      transcription: 'Almocei arroz branco 100g',
      foods: [{ name: 'Arroz branco', weight: 100, calories: 128, protein: 3, carbs: 28, fats: 0 }],
      explanation: 'Arroz branco.',
    };

    let result: FoodVoiceResponse | undefined;
    service.analyzeFoodVoice(audio, 'audio.webm').subscribe(r => (result = r));

    const req = http.expectOne(`${environment.apiBaseUrl}/ai/food/voice`);
    expect(req.request.method).toBe('POST');
    const sent = (req.request.body as FormData).get('audio');
    expect(sent).toBeInstanceOf(File);
    expect((sent as File).name).toBe('audio.webm');

    req.flush(response);
    expect(result).toEqual(response);
  });
});
