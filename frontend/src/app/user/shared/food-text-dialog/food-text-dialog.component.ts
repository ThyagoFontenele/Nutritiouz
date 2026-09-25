import { Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { toSignal } from '@angular/core/rxjs-interop';
import { Subscription } from 'rxjs';
import { MatButtonModule } from '@angular/material/button';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { AiService, FoodPhotoResponse } from '../../../shared/ai.service';
import { AudioRecorderError, AudioRecorderService, AudioRecording } from '../../../shared/audio-recorder.service';

export type FoodTextState = 'idle' | 'starting' | 'recording' | 'transcribing' | 'analyzing';

export interface FoodTextDialogResult {
  /** A descrição enviada, que a revisão mostra no topo. */
  text: string;
  response: FoodPhotoResponse;
}

/** Mesmo limite do backend. */
export const FOOD_TEXT_MAX_LENGTH = 1000;
/** A gravação para sozinha aqui: basta para uma refeição e mantém o áudio pequeno. */
export const FOOD_AUDIO_MAX_SECONDS = 60;
const FOOD_AUDIO_MIN_MS = 1000;

/**
 * Registro por texto: o usuário descreve o que comeu e pode ditar pelo
 * microfone, que transcreve o áudio para dentro do campo (onde ele ainda pode
 * corrigir). "Analisar" manda o texto para a IA aqui mesmo e fecha com a
 * resposta para quem abriu mostrar a revisão; cancelar fecha sem valor.
 */
@Component({
  selector: 'app-food-text-dialog',
  imports: [
    ReactiveFormsModule,
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatFormFieldModule,
    MatInputModule,
    MatIconModule,
    MatProgressBarModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './food-text-dialog.component.html',
  styleUrl: './food-text-dialog.component.scss',
})
export class FoodTextDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<FoodTextDialogComponent, FoodTextDialogResult>);
  readonly #recorder = inject(AudioRecorderService);
  readonly #aiService = inject(AiService);

  readonly maxLength = FOOD_TEXT_MAX_LENGTH;
  readonly maxSeconds = FOOD_AUDIO_MAX_SECONDS;

  readonly text = new FormControl('', {
    nonNullable: true,
    validators: [Validators.required, Validators.maxLength(FOOD_TEXT_MAX_LENGTH)],
  });
  readonly #textValue = toSignal(this.text.valueChanges, { initialValue: this.text.value });

  readonly state = signal<FoodTextState>('idle');
  readonly elapsedSeconds = signal(0);
  readonly error = signal<string | null>(null);

  readonly busy = computed(() => this.state() !== 'idle');
  readonly textLength = computed(() => this.#textValue().length);
  readonly canAnalyze = computed(() => {
    const text = this.#textValue().trim();
    return this.state() === 'idle' && text.length > 0 && text.length <= this.maxLength;
  });
  readonly progress = computed(() => (this.elapsedSeconds() / this.maxSeconds) * 100);
  readonly elapsedLabel = computed(() => formatSeconds(this.elapsedSeconds()));
  readonly maxLabel = formatSeconds(FOOD_AUDIO_MAX_SECONDS);

  #startedAt = 0;
  #timer: ReturnType<typeof setInterval> | null = null;
  #request: Subscription | null = null;

  constructor() {
    // Fechar a dialog no meio da gravação não pode deixar o microfone aberto.
    inject(DestroyRef).onDestroy(() => {
      this.#stopTimer();
      this.#recorder.cancel();
      this.#request?.unsubscribe();
    });
  }

  toggleRecording(): void {
    if (this.state() === 'recording') {
      void this.stopRecording();
    } else if (this.state() === 'idle') {
      void this.startRecording();
    }
  }

  async startRecording(): Promise<void> {
    this.error.set(null);
    this.state.set('starting');

    try {
      await this.#recorder.start();
    } catch (e) {
      this.#fail(e instanceof AudioRecorderError ? e.message : 'Não foi possível acessar o microfone.');
      return;
    }

    this.#startedAt = Date.now();
    this.elapsedSeconds.set(0);
    this.state.set('recording');
    this.#timer = setInterval(() => {
      const elapsed = Math.floor((Date.now() - this.#startedAt) / 1000);
      this.elapsedSeconds.set(Math.min(elapsed, this.maxSeconds));
      if (elapsed >= this.maxSeconds) {
        void this.stopRecording();
      }
    }, 250);
  }

  async stopRecording(): Promise<void> {
    if (this.state() !== 'recording') return;

    this.#stopTimer();
    const durationMs = Date.now() - this.#startedAt;
    this.state.set('transcribing');

    let recording: AudioRecording;
    try {
      recording = await this.#recorder.stop();
    } catch {
      this.#fail('Não foi possível gravar o áudio. Tente de novo.');
      return;
    }

    if (durationMs < FOOD_AUDIO_MIN_MS) {
      this.#fail('Gravação muito curta. Fale o que você comeu e toque de novo para parar.');
      return;
    }

    this.#request = this.#aiService.transcribeAudio(recording.blob, recording.filename).subscribe({
      next: response => {
        this.#appendText(response.text);
        this.state.set('idle');
      },
      error: (e: HttpErrorResponse) => this.#fail(errorMessage(e, 'Erro ao transcrever o áudio. Tente novamente mais tarde.')),
    });
  }

  analyze(): void {
    if (!this.canAnalyze()) {
      this.text.markAsTouched();
      return;
    }

    const text = this.text.value.trim();
    this.error.set(null);
    this.state.set('analyzing');

    this.#request = this.#aiService.analyzeFoodText(text).subscribe({
      next: response => this.#dialogRef.close({ text, response }),
      error: (e: HttpErrorResponse) => this.#fail(errorMessage(e, 'Erro ao analisar a descrição. Tente novamente mais tarde.')),
    });
  }

  cancel(): void {
    this.#dialogRef.close();
  }

  /** A transcrição entra depois do que já foi escrito: assim dá para ditar aos poucos. */
  #appendText(transcription: string): void {
    const current = this.text.value.trim();
    this.text.setValue(current ? `${current} ${transcription}` : transcription);
    this.text.markAsTouched();
  }

  #fail(message: string): void {
    this.state.set('idle');
    this.error.set(message);
  }

  #stopTimer(): void {
    if (this.#timer !== null) {
      clearInterval(this.#timer);
      this.#timer = null;
    }
  }
}

// Esses status trazem uma mensagem para o usuário: texto ou áudio sem
// alimento, formato ou tamanho inválido.
function errorMessage(e: HttpErrorResponse, fallback: string): string {
  return [400, 413, 422].includes(e.status) && e.error?.message ? e.error.message : fallback;
}

function formatSeconds(total: number): string {
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  return `${minutes}:${seconds.toString().padStart(2, '0')}`;
}
