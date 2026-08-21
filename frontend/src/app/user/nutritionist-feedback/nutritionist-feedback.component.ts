import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { MatIconModule } from '@angular/material/icon';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { NutritiouzToolbarComponent } from '../../shared/nutritiouz-toolbar/nutritiouz-toolbar.component';
import { AiInteractionCardComponent } from '../../shared/ai-interaction-card/ai-interaction-card.component';
import { AiFeedbackNotificationService } from '../../shared/ai-feedback-notification.service';
import { SnackbarService } from '../../shared/snackbar.service';
import { AiFeedbackRating, AiHistoryEntry } from '../../shared/ai-history.model';

/**
 * Feedback que o nutricionista deixou sobre as interações do paciente com a IA.
 *
 * Somente leitura: o paciente não responde aqui. A conversa livre entre os dois
 * é outra feature — por isso esta tela não se chama nem se parece com um chat.
 */
@Component({
  selector: 'app-nutritionist-feedback',
  templateUrl: './nutritionist-feedback.component.html',
  styleUrl: './nutritionist-feedback.component.scss',
  imports: [
    DatePipe,
    MatIconModule,
    MatProgressSpinnerModule,
    NutritiouzToolbarComponent,
    AiInteractionCardComponent,
  ],
})
export class NutritionistFeedbackComponent implements OnInit {
  readonly #feedbackNotification = inject(AiFeedbackNotificationService);
  readonly #snackbar = inject(SnackbarService);

  readonly Rating = AiFeedbackRating;

  entries = signal<AiHistoryEntry[]>([]);
  loading = signal(true);

  ngOnInit(): void {
    this.#feedbackNotification.listFeedback().subscribe({
      next: entries => {
        this.entries.set(entries);
        this.loading.set(false);
        this.#markAllRead();
      },
      error: () => {
        this.#snackbar.open('Erro ao carregar o feedback do nutricionista');
        this.loading.set(false);
      },
    });
  }

  ratingLabel(rating: AiFeedbackRating): string {
    return rating === AiFeedbackRating.Like
      ? 'Seu nutricionista concordou com esta resposta'
      : 'Seu nutricionista discordou desta resposta';
  }

  /**
   * Marca tudo como lido no servidor, mas mantém o destaque de "novo" nos itens
   * já carregados: o paciente precisa ver o que era novidade nesta abertura, e
   * apagar a marcação na hora tiraria isso da tela na frente dele.
   */
  #markAllRead(): void {
    if (!this.entries().some(entry => entry.unread)) {
      return;
    }

    this.#feedbackNotification.markAllRead().subscribe({
      next: () => this.#feedbackNotification.clearUnread(),
      error: () => {
        // Sem aviso: o badge volta a bater na próxima carga.
      },
    });
  }
}
