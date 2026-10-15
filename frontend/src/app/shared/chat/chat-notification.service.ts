import { inject, Injectable, signal } from '@angular/core';

import { ChatService } from './chat.service';

/**
 * Badge do chat na home do paciente.
 *
 * Compartilhado porque quem mostra e quem zera não estão na mesma rota: a
 * toolbar da tela principal mostra o ponto, e a tela do chat é que marca tudo
 * como lido. Conta mensagens do nutricionista e feedback sobre a IA não lidos.
 */
@Injectable({
  providedIn: 'root',
})
export class ChatNotificationService {
  readonly #chat = inject(ChatService);

  readonly unreadCount = signal(0);
  readonly hasNutritionist = signal(false);

  /**
   * Recalcula na carga da tela principal. O tempo real fica só dentro do chat:
   * manter um stream aberto o tempo todo só para o ponto não compensa.
   */
  refresh(): void {
    this.#chat.unread(this.#chat.patientBase).subscribe({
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

  clearUnread(): void {
    this.unreadCount.set(0);
  }
}
