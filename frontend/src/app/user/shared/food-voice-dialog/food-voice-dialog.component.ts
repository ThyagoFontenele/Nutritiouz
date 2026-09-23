import { Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { Subscription } from 'rxjs';
import { MatButtonModule } from '@angular/material/button';
import { MatDialogActions, MatDialogContent, MatDialogRef, MatDialogTitle } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { AiService, FoodVoiceResponse } from '../../../shared/ai.service';
import { AudioRecorderError, AudioRecorderService, AudioRecording } from '../../../shared/audio-recorder.service';

export type FoodVoiceState = 'idle' | 'starting' | 'recording' | 'processing';

/** A gravação para sozinha aqui: basta para uma refeição e mantém o áudio pequeno. */
export const FOOD_VOICE_MAX_SECONDS = 60;
const FOOD_VOICE_MIN_MS = 1000;

/**
 * Registro por voz: o usuário grava o que comeu e o áudio vai para a IA aqui
 * mesmo. Fecha com a resposta da IA para quem abriu mostrar a revisão, ou sem
 * valor quando o usuário cancela.
 */
@Component({
  selector: 'app-food-voice-dialog',
  imports: [
    MatDialogTitle,
    MatDialogContent,
    MatDialogActions,
    MatButtonModule,
    MatIconModule,
    MatProgressBarModule,
    MatProgressSpinnerModule,
  ],
  templateUrl: './food-voice-dialog.component.html',
  styleUrl: './food-voice-dialog.component.scss',
})
export class FoodVoiceDialogComponent {
  readonly #dialogRef = inject(MatDialogRef<FoodVoiceDialogComponent, FoodVoiceResponse>);
  readonly #recorder = inject(AudioRecorderService);
  readonly #aiService = inject(AiService);

  readonly maxSeconds = FOOD_VOICE_MAX_SECONDS;
  readonly state = signal<FoodVoiceState>('idle');
  readonly elapsedSeconds = signal(0);
  readonly error = signal<string | null>(null);

  readonly progress = computed(() => (this.elapsedSeconds() / this.maxSeconds) * 100);
  readonly elapsedLabel = computed(() => formatSeconds(this.elapsedSeconds()));
  readonly maxLabel = formatSeconds(FOOD_VOICE_MAX_SECONDS);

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
      void this.stop();
    } else if (this.state() === 'idle') {
      void this.start();
    }
  }

  async start(): Promise<void> {
    this.error.set(null);
    this.state.set('starting');

    try {
      await this.#recorder.start();
    } catch (e) {
      this.state.set('idle');
      this.error.set(e instanceof AudioRecorderError ? e.message : 'Não foi possível acessar o microfone.');
      return;
    }

    this.#startedAt = Date.now();
    this.elapsedSeconds.set(0);
    this.state.set('recording');
    this.#timer = setInterval(() => {
      const elapsed = Math.floor((Date.now() - this.#startedAt) / 1000);
      this.elapsedSeconds.set(Math.min(elapsed, this.maxSeconds));
      if (elapsed >= this.maxSeconds) {
        void this.stop();
      }
    }, 250);
  }

  async stop(): Promise<void> {
    if (this.state() !== 'recording') return;

    this.#stopTimer();
    const durationMs = Date.now() - this.#startedAt;
    this.state.set('processing');

    let recording: AudioRecording;
    try {
      recording = await this.#recorder.stop();
    } catch {
      this.#fail('Não foi possível gravar o áudio. Tente de novo.');
      return;
    }

    if (durationMs < FOOD_VOICE_MIN_MS) {
      this.#fail('Gravação muito curta. Fale o que você comeu e toque de novo para parar.');
      return;
    }

    this.#request = this.#aiService.analyzeFoodVoice(recording.blob, recording.filename).subscribe({
      next: response => this.#dialogRef.close(response),
      error: (e: HttpErrorResponse) => {
        // Esses status trazem uma mensagem para o usuário: áudio sem
        // alimento, formato ou tamanho inválido.
        const message = [400, 413, 422].includes(e.status) && e.error?.message
          ? e.error.message
          : 'Erro ao analisar o áudio. Tente novamente mais tarde.';
        this.#fail(message);
      },
    });
  }

  cancel(): void {
    this.#dialogRef.close();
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

function formatSeconds(total: number): string {
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  return `${minutes}:${seconds.toString().padStart(2, '0')}`;
}
