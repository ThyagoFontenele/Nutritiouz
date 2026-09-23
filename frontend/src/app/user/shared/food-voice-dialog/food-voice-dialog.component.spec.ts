import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialogRef } from '@angular/material/dialog';

import { environment } from '../../../../environments/environment';
import { FoodVoiceResponse } from '../../../shared/ai.service';
import { AudioRecorderError, AudioRecorderService, AudioRecording } from '../../../shared/audio-recorder.service';
import { FOOD_VOICE_MAX_SECONDS, FoodVoiceDialogComponent } from './food-voice-dialog.component';

describe('FoodVoiceDialogComponent', () => {
  let component: FoodVoiceDialogComponent;
  let fixture: ComponentFixture<FoodVoiceDialogComponent>;
  let http: HttpTestingController;
  let dialogRef: { close: jasmine.Spy };
  let recorder: jasmine.SpyObj<AudioRecorderService>;

  const recording: AudioRecording = { blob: new Blob(['fake'], { type: 'audio/webm' }), filename: 'audio.webm' };
  const response: FoodVoiceResponse = {
    transcription: 'Hoje almocei arroz branco 100g',
    foods: [{ name: 'Arroz branco', weight: 100, calories: 128, protein: 3, carbs: 28, fats: 0 }],
    explanation: 'Arroz branco.',
  };

  beforeEach(async () => {
    jasmine.clock().install();
    jasmine.clock().mockDate(new Date(2026, 8, 23, 12, 0, 0));

    dialogRef = { close: jasmine.createSpy('close') };
    recorder = jasmine.createSpyObj<AudioRecorderService>('AudioRecorderService', ['start', 'stop', 'cancel']);
    recorder.start.and.resolveTo();
    recorder.stop.and.resolveTo(recording);

    await TestBed.configureTestingModule({
      imports: [FoodVoiceDialogComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: dialogRef },
        { provide: AudioRecorderService, useValue: recorder },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(FoodVoiceDialogComponent);
    component = fixture.componentInstance;
    http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
    jasmine.clock().uninstall();
  });

  it('mostra o exemplo de como registrar', () => {
    expect(fixture.nativeElement.textContent).toContain('arroz branco 100g, feijão 200g e frango desfiado 100g');
    expect(component.state()).toBe('idle');
  });

  it('grava, envia o áudio para a IA e fecha com a resposta', async () => {
    await component.start();
    expect(component.state()).toBe('recording');

    jasmine.clock().tick(3000);
    expect(component.elapsedSeconds()).toBe(3);

    await component.stop();
    expect(component.state()).toBe('processing');

    const req = http.expectOne(`${environment.apiBaseUrl}/ai/food/voice`);
    expect(((req.request.body as FormData).get('audio') as File).name).toBe('audio.webm');
    req.flush(response);

    expect(dialogRef.close).toHaveBeenCalledWith(response);
  });

  it('para sozinho ao chegar no limite de tempo', async () => {
    await component.start();
    jasmine.clock().tick(FOOD_VOICE_MAX_SECONDS * 1000);
    // O stop() disparado pelo timer espera o recorder.stop() (uma promise).
    await Promise.resolve();
    await Promise.resolve();

    expect(recorder.stop).toHaveBeenCalled();
    http.expectOne(`${environment.apiBaseUrl}/ai/food/voice`).flush(response);
    expect(dialogRef.close).toHaveBeenCalledWith(response);
  });

  it('descarta gravação muito curta sem chamar a IA', async () => {
    await component.start();
    jasmine.clock().tick(300);
    await component.stop();

    expect(component.state()).toBe('idle');
    expect(component.error()).toContain('muito curta');
  });

  it('mostra a mensagem do backend quando a IA não acha alimento', async () => {
    await component.start();
    jasmine.clock().tick(2000);
    await component.stop();

    http.expectOne(`${environment.apiBaseUrl}/ai/food/voice`).flush(
      { message: 'Não identificamos alimentos no que você falou. Tente de novo.' },
      { status: 422, statusText: 'Unprocessable Entity' },
    );

    expect(component.state()).toBe('idle');
    expect(component.error()).toBe('Não identificamos alimentos no que você falou. Tente de novo.');
    expect(dialogRef.close).not.toHaveBeenCalled();
  });

  it('mostra o erro do microfone quando a permissão é negada', async () => {
    recorder.start.and.rejectWith(new AudioRecorderError('Permita o acesso ao microfone para gravar.'));

    await component.start();

    expect(component.state()).toBe('idle');
    expect(component.error()).toBe('Permita o acesso ao microfone para gravar.');
  });

  it('cancelar fecha a dialog e libera o microfone', async () => {
    await component.start();

    component.cancel();
    fixture.destroy();

    expect(dialogRef.close).toHaveBeenCalledWith();
    expect(recorder.cancel).toHaveBeenCalled();
  });
});
