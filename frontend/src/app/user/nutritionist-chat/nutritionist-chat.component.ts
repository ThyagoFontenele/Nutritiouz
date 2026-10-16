import { Component, inject, signal } from '@angular/core';
import { MatIconModule } from '@angular/material/icon';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { ChatThreadComponent } from '../../shared/chat/chat-thread/chat-thread.component';
import { ChatNotificationService } from '../../shared/chat/chat-notification.service';
import { injectChatSession } from '../../shared/chat/chat-session';
import { ChatService } from '../../shared/chat/chat.service';
import { ChatSender } from '../../shared/chat/chat.model';
import { NutritionistService } from '../../nutritionist/nutritionist.service';

/**
 * Chat do paciente com o nutricionista. Além das mensagens dos dois, mostra o
 * feedback que o nutricionista deixou sobre as respostas da IA — era o que esta
 * tela mostrava antes de virar conversa.
 */
@Component({
  selector: 'app-nutritionist-chat',
  template: `
    <app-nutritiouz-toolbar [backButton]="true">
      <span toolbarTitle class="chat-title">
        <mat-icon>account_circle</mat-icon>
        <span class="chat-title-name">{{ nutritionistName() ?? 'Nutricionista' }}</span>
      </span>
    </app-nutritiouz-toolbar>
    <app-chat-thread
      [session]="session"
      emptyText="Escreva para o seu nutricionista. Quando ele comentar alguma resposta que a IA te deu, o comentário também aparece aqui."></app-chat-thread>
  `,
  styleUrl: '../../shared/chat/chat-toolbar-title.scss',
  imports: [MatIconModule, NutritiouzToolbarComponent, ChatThreadComponent],
})
export class NutritionistChatComponent {
  readonly #notification = inject(ChatNotificationService);

  readonly session = injectChatSession({
    base: inject(ChatService).patientBase,
    me: ChatSender.Patient,
    onRead: () => this.#notification.clearUnread(),
  });

  readonly nutritionistName = signal<string | null>(null);

  constructor() {
    inject(NutritionistService).getMyNutritionist().subscribe({
      next: nutritionist => this.nutritionistName.set(nutritionist?.name ?? null),
      error: () => {
        // O nome é só o cabeçalho da conversa; sem ele a tela funciona igual.
      },
    });
  }
}
