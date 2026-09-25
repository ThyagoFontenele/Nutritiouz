import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialogRef } from '@angular/material/dialog';

import { environment } from '../../../../environments/environment';
import { FoodPhotoResponse } from '../../../shared/ai.service';
import { AudioRecorderError, AudioRecorderService, AudioRecording } from '../../../shared/audio-recorder.service';
import { FOOD_AUDIO_MAX_SECONDS, FOOD_TEXT_MAX_LENGTH, FoodTextDialogComponent } from './food-text-dialog.component';

describe('FoodTextDialogComponent', () => {
  let component: FoodTextDialogComponent;
  let fixture: ComponentFixture<FoodTextDialogComponent>;
  let http: HttpTestingController;
  let dialogRef: { close: jasmine.Spy };
  let recorder: jasmine.SpyObj<AudioRecorderService>;

  const transcribeUrl = `${environment.apiBaseUrl}/ai/food/transcribe`;
  const textUrl = `${environment.apiBaseUrl}/ai/food/text`;
  const recording: AudioRecording = { blob: new Blob(['fake'], { type: 'audio/webm' }), filename: 'audio.webm' };
  const response: FoodPhotoResponse = {
    foods: [{ name: 'Arroz branco', weight: 100, calories: 128, protein: 3, carbs: 28, fats: 0 }],
    explanation: 'Arroz branco.',
  };

  async function record(ms: number): Promise<void> {
    await component.startRecording();
    jasmine.clock().tick(ms);
    await component.stopRecording();
  }

  beforeEach(async () => {
    jasmine.clock().install();
    jasmine.clock().mockDate(new Date(2026, 8, 25, 12, 0, 0));

    dialogRef = { close: jasmine.createSpy('close') };
    recorder = jasmine.createSpyObj<AudioRecorderService>('AudioRecorderService', ['start', 'stop', 'cancel']);
    recorder.start.and.resolveTo();
    recorder.stop.and.resolveTo(recording);

    await TestBed.configureTestingModule({
      imports: [FoodTextDialogComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: MatDialogRef, useValue: dialogRef },
        { provide: AudioRecorderService, useValue: recorder },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(FoodTextDialogComponent);
    component = fixture.componentInstance;
    http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
  });

  afterEach(() => {
    http.verify();
    jasmine.clock().uninstall();
  });

  it('mostra o exemplo e só libera "Analisar" com texto', () => {
    expect(fixture.nativeElement.textContent).toContain('arroz branco 100g, feijão 200g e frango desfiado 100g');
    expect(component.canAnalyze()).toBeFalse();

    component.text.setValue('   ');
    expect(component.canAnalyze()).toBeFalse();

    component.text.setValue('Almocei arroz');
    expect(component.canAnalyze()).toBeTrue();
  });

  it('envia o texto digitado para a IA e fecha com a resposta', () => {
    component.text.setValue('  Almocei arroz branco 100g  ');
    component.analyze();
    expect(component.state()).toBe('analyzing');

    const req = http.expectOne(textUrl);
    expect(req.request.body).toEqual({ text: 'Almocei arroz branco 100g' });
    req.flush(response);

    expect(dialogRef.close).toHaveBeenCalledWith({ text: 'Almocei arroz branco 100g', response });
  });

  it('transcreve o áudio para dentro do campo, depois do que já foi escrito', async () => {
    component.text.setValue('Café com leite.');

    await record(3000);
    expect(component.state()).toBe('transcribing');

    const req = http.expectOne(transcribeUrl);
    expect(((req.request.body as FormData).get('audio') as File).name).toBe('audio.webm');
    req.flush({ text: 'Almocei arroz branco 100g' });

    expect(component.state()).toBe('idle');
    expect(component.text.value).toBe('Café com leite. Almocei arroz branco 100g');
    // Transcrever não manda nada para a análise nem fecha a dialog.
    expect(dialogRef.close).not.toHaveBeenCalled();
  });

  it('para de gravar sozinho ao chegar no limite de tempo', async () => {
    await component.startRecording();
    jasmine.clock().tick(FOOD_AUDIO_MAX_SECONDS * 1000);
    // O stopRecording() disparado pelo timer espera o recorder.stop() (uma promise).
    await Promise.resolve();
    await Promise.resolve();

    expect(recorder.stop).toHaveBeenCalled();
    http.expectOne(transcribeUrl).flush({ text: 'Arroz' });
    expect(component.text.value).toBe('Arroz');
  });

  it('descarta gravação muito curta sem chamar a IA', async () => {
    await record(300);

    expect(component.state()).toBe('idle');
    expect(component.error()).toContain('muito curta');
  });

  it('mostra a mensagem do backend quando a IA não acha alimento', () => {
    component.text.setValue('Hoje fui trabalhar cedo');
    component.analyze();

    http.expectOne(textUrl).flush(
      { message: 'Não identificamos alimentos na descrição. Tente descrever de outro jeito.' },
      { status: 422, statusText: 'Unprocessable Entity' },
    );

    expect(component.state()).toBe('idle');
    expect(component.error()).toBe('Não identificamos alimentos na descrição. Tente descrever de outro jeito.');
    expect(component.text.value).toBe('Hoje fui trabalhar cedo');
    expect(dialogRef.close).not.toHaveBeenCalled();
  });

  it('não analisa texto acima do limite', () => {
    component.text.setValue('a'.repeat(FOOD_TEXT_MAX_LENGTH + 1));
    component.analyze();

    expect(component.canAnalyze()).toBeFalse();
    http.expectNone(textUrl);
  });

  it('mostra o erro do microfone quando a permissão é negada', async () => {
    recorder.start.and.rejectWith(new AudioRecorderError('Permita o acesso ao microfone para gravar.'));

    await component.startRecording();

    expect(component.state()).toBe('idle');
    expect(component.error()).toBe('Permita o acesso ao microfone para gravar.');
  });

  it('cancelar fecha a dialog e libera o microfone', async () => {
    await component.startRecording();

    component.cancel();
    fixture.destroy();

    expect(dialogRef.close).toHaveBeenCalledWith();
    expect(recorder.cancel).toHaveBeenCalled();
  });
});
