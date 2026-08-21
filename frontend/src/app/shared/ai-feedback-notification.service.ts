import { HttpClient } from '@angular/common/http';
import { inject, Injectable, signal } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../environments/environment';
import { AiFeedbackUnread, AiHistoryEntry } from './ai-history.model';

/**
 * Estado de feedback não lido do paciente.
 *
 * Compartilhado porque quem lê e quem escreve não estão na mesma rota: a toolbar
 * da tela principal mostra o badge, e a tela de feedback é que o zera. São só um
 * contador e um booleano, sem derivações — daí signals num serviço, e não um
 * store no molde do UserMealStore.
 */
@Injectable({
  providedIn: 'root',
})
export class AiFeedbackNotificationService {
  readonly #httpClient = inject(HttpClient);

  readonly unreadCount = signal(0);
  readonly hasNutritionist = signal(false);

  listFeedback(): Observable<AiHistoryEntry[]> {
    return this.#httpClient.get<AiHistoryEntry[]>(`${environment.apiBaseUrl}/user/ai-feedback`);
  }

  /**
   * Recalcula na carga. Não há polling nem tempo real: o badge aparece quando o
   * paciente abre o app ou volta para a tela principal.
   */
  refresh(): void {
    this.#httpClient.get<AiFeedbackUnread>(`${environment.apiBaseUrl}/user/ai-feedback/unread`).subscribe({
      next: status => {
        this.hasNutritionist.set(status.hasNutritionist);
        this.unreadCount.set(status.unreadCount);
      },
      error: () => {
        // O badge é acessório: falhar aqui não pode atrapalhar o resto do app.
        // Sem o dado, não mostramos o ícone.
        this.hasNutritionist.set(false);
        this.unreadCount.set(0);
      },
    });
  }

  /** Marca tudo como lido de uma vez. Abrir a tela basta. */
  markAllRead(): Observable<void> {
    return this.#httpClient.post<void>(`${environment.apiBaseUrl}/user/ai-feedback/read`, {});
  }

  clearUnread(): void {
    this.unreadCount.set(0);
  }
}
