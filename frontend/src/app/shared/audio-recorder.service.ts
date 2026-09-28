import { Injectable } from '@angular/core';

export interface AudioRecording {
  blob: Blob;
  /** Nome com a extensão do formato gravado, que a IA usa para ler o áudio. */
  filename: string;
}

/** Erro com uma mensagem já pronta para mostrar ao usuário. */
export class AudioRecorderError extends Error {}

// Em ordem de preferência. Chrome/Firefox/Android gravam WebM (opus); o
// Safari/iOS só grava MP4 (AAC).
const MIME_TYPES = ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg;codecs=opus'];

/**
 * Grava áudio do microfone com o MediaRecorder. Isolado num serviço para as
 * dialogs não dependerem da API do navegador (e poderem ser testadas com um
 * gravador falso).
 */
@Injectable({
  providedIn: 'root'
})
export class AudioRecorderService {
  #stream: MediaStream | null = null;
  #recorder: MediaRecorder | null = null;
  #chunks: Blob[] = [];
  // Invalida um start() que ainda espera a permissão quando cancel() chega antes.
  #session = 0;

  async start(): Promise<void> {
    // mediaDevices só existe em contexto seguro (HTTPS ou localhost).
    if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      throw new AudioRecorderError('Gravação de áudio indisponível neste navegador.');
    }

    this.cancel();
    const session = this.#session;

    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    } catch (e) {
      throw new AudioRecorderError(microphoneErrorMessage(e));
    }

    if (session !== this.#session) {
      stream.getTracks().forEach(track => track.stop());
      throw new AudioRecorderError('Gravação cancelada.');
    }

    const mimeType = MIME_TYPES.find(type => MediaRecorder.isTypeSupported(type));
    const recorder = new MediaRecorder(stream, mimeType ? { mimeType } : undefined);
    recorder.ondataavailable = event => {
      if (event.data.size > 0) {
        this.#chunks.push(event.data);
      }
    };

    this.#stream = stream;
    this.#recorder = recorder;
    this.#chunks = [];
    recorder.start();
  }

  stop(): Promise<AudioRecording> {
    const recorder = this.#recorder;
    if (!recorder || recorder.state === 'inactive') {
      return Promise.reject(new AudioRecorderError('Nenhuma gravação em andamento.'));
    }

    return new Promise(resolve => {
      recorder.onstop = () => {
        const type = recorder.mimeType || 'audio/webm';
        const blob = new Blob(this.#chunks, { type });
        this.#release();
        resolve({ blob, filename: 'audio' + extensionFor(type) });
      };
      recorder.stop();
    });
  }

  /** Descarta a gravação e libera o microfone (apaga o indicador do sistema). */
  cancel(): void {
    this.#session++;
    if (this.#recorder && this.#recorder.state !== 'inactive') {
      this.#recorder.onstop = null;
      this.#recorder.stop();
    }
    this.#release();
  }

  #release(): void {
    this.#stream?.getTracks().forEach(track => track.stop());
    this.#stream = null;
    this.#recorder = null;
    this.#chunks = [];
  }
}

function extensionFor(mimeType: string): string {
  if (mimeType.includes('mp4')) return '.mp4';
  if (mimeType.includes('ogg')) return '.ogg';
  return '.webm';
}

function microphoneErrorMessage(error: unknown): string {
  const name = error instanceof DOMException ? error.name : '';
  switch (name) {
    case 'NotAllowedError':
    case 'SecurityError':
      return 'Permita o acesso ao microfone para gravar.';
    case 'NotFoundError':
      return 'Nenhum microfone encontrado.';
    case 'NotReadableError':
      return 'O microfone está sendo usado por outro aplicativo.';
    default:
      return 'Não foi possível acessar o microfone.';
  }
}
