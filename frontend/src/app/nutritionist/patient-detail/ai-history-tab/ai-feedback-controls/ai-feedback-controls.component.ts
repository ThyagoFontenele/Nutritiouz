import { Component, computed, inject, input, OnInit, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatButtonModule } from '@angular/material/button';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { map, Observable } from 'rxjs';

import { NutritionistService } from '../../../nutritionist.service';
import { SnackbarService } from '../../../../shared/snackbar.service';
import {
  AI_FEEDBACK_MAX_COMMENT_LENGTH,
  AiFeedback,
  AiFeedbackRating,
  AiHistoryEntry,
} from '../../../../shared/ai-history.model';

type SaveState = 'idle' | 'saving' | 'error';

interface PendingSave {
  rating: AiFeedbackRating | null;
  comment: string;
  remove: boolean;
}

/**
 * Avaliação e comentário do nutricionista sobre uma interação com a IA.
 *
 * O estado exibido é sempre o último que o servidor confirmou. Numa falha nada
 * muda na tela além do aviso de erro — nunca mostramos como salvo um feedback
 * que não chegou ao banco, e o botão de tentar de novo reenvia a mesma coisa.
 */
@Component({
  selector: 'app-ai-feedback-controls',
  templateUrl: './ai-feedback-controls.component.html',
  styleUrl: './ai-feedback-controls.component.scss',
  imports: [
    FormsModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatProgressSpinnerModule,
  ],
})
export class AiFeedbackControlsComponent implements OnInit {
  readonly #nutritionistService = inject(NutritionistService);
  readonly #snackbar = inject(SnackbarService);

  entry = input.required<AiHistoryEntry>();
  patientId = input.required<number>();

  readonly Rating = AiFeedbackRating;
  readonly maxCommentLength = AI_FEEDBACK_MAX_COMMENT_LENGTH;

  /** Estado confirmado pelo servidor. */
  rating = signal<AiFeedbackRating | null>(null);
  comment = signal('');

  /** Rascunho do comentário, só vira estado real em confirmação explícita. */
  draftComment = signal('');
  editingComment = signal(false);
  state = signal<SaveState>('idle');

  #pending: PendingSave | null = null;

  readonly saving = computed(() => this.state() === 'saving');
  readonly failed = computed(() => this.state() === 'error');
  readonly hasFeedback = computed(() => this.rating() !== null || this.comment() !== '');

  ngOnInit(): void {
    const feedback = this.entry().feedback;
    if (feedback) {
      this.rating.set(feedback.rating);
      this.comment.set(feedback.comment);
    }
  }

  isActive(rating: AiFeedbackRating): boolean {
    return this.rating() === rating;
  }

  /**
   * Uma chamada só resolve os três casos: marcar, desmarcar e trocar de like
   * para dislike. Não existe passo intermediário de desmarcar antes de trocar.
   */
  toggleRating(next: AiFeedbackRating): void {
    this.#save(this.rating() === next ? null : next, this.comment(), false);
  }

  startEditingComment(): void {
    this.draftComment.set(this.comment());
    this.editingComment.set(true);
  }

  cancelEditingComment(): void {
    this.editingComment.set(false);
    this.draftComment.set('');
  }

  confirmComment(): void {
    this.#save(this.rating(), this.draftComment().trim(), false);
  }

  removeFeedback(): void {
    this.#save(null, '', true);
  }

  retry(): void {
    if (!this.#pending) {
      return;
    }

    this.#save(this.#pending.rating, this.#pending.comment, this.#pending.remove);
  }

  #save(rating: AiFeedbackRating | null, comment: string, remove: boolean): void {
    this.#pending = { rating, comment, remove };
    this.state.set('saving');

    // As duas rotas convergem para o mesmo tipo: nulo significa "não há mais
    // feedback", venha isso de um DELETE explícito ou de um PUT sem avaliação e
    // sem comentário.
    const request: Observable<AiFeedback | null> = remove
      ? this.#nutritionistService.deleteAiFeedback(this.patientId(), this.entry().id).pipe(map(() => null))
      : this.#nutritionistService.saveAiFeedback(this.patientId(), this.entry().id, { rating, comment });

    request.subscribe({
      next: feedback => {
        // Um feedback sem avaliação e sem comentário deixa de existir, e o
        // servidor devolve nulo. O card volta ao estado limpo, idêntico ao de
        // uma interação que nunca foi avaliada.
        this.rating.set(feedback?.rating ?? null);
        this.comment.set(feedback?.comment ?? '');
        this.editingComment.set(false);
        this.draftComment.set('');
        this.state.set('idle');
        this.#pending = null;
      },
      error: () => {
        // Nada de rating/comment muda aqui: a tela continua mostrando o que o
        // servidor confirmou por último.
        this.state.set('error');
        this.#snackbar.open('Erro ao salvar o feedback');
      },
    });
  }
}
