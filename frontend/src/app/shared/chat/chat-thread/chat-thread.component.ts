import { afterRenderEffect, Component, computed, ElementRef, inject, input, signal, viewChild } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { TextFieldModule } from '@angular/cdk/text-field';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatIconModule } from '@angular/material/icon';
import { MatInputModule } from '@angular/material/input';
import { MatMenuModule } from '@angular/material/menu';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';

import { AiInteractionCardComponent } from '../../ai-interaction-card/ai-interaction-card.component';
import { AiFeedbackRating } from '../../ai-history.model';
import { ConfirmationDialogComponent, ConfirmationDialogData } from '../../confirmation-dialog/confirmation-dialog.component';
import { ChatSession } from '../chat-session';
import { CHAT_MESSAGE_MAX_LENGTH, ChatFeedbackItem, chatItemKey, ChatMessageItem, ChatSender } from '../chat.model';

interface ChatRow {
  key: string;
  message: ChatMessageItem | null;
  feedback: ChatFeedbackItem | null;
  mine: boolean;
  /** Rótulo do dia quando este item abre um dia novo na conversa. */
  day: string | null;
  firstNew: boolean;
}

/** Distância do fim, em px, em que a lista ainda conta como "no fim". */
const STICK_THRESHOLD_PX = 80;
/** A partir de quantos caracteres restantes o contador aparece. */
const COUNTER_THRESHOLD = 200;

/**
 * A conversa em si, usada pelo paciente e pelo nutricionista: a lista de
 * mensagens e feedback sobre a IA, e o campo de escrever embaixo.
 *
 * Quem decide o que é "meu" é `session.me`; o resto da tela é igual para os dois.
 */
@Component({
  selector: 'app-chat-thread',
  templateUrl: './chat-thread.component.html',
  styleUrl: './chat-thread.component.scss',
  imports: [
    DatePipe,
    FormsModule,
    TextFieldModule,
    MatButtonModule,
    MatFormFieldModule,
    MatIconModule,
    MatInputModule,
    MatMenuModule,
    MatProgressSpinnerModule,
    AiInteractionCardComponent,
  ],
})
export class ChatThreadComponent {
  readonly #dialog = inject(MatDialog);

  readonly session = input.required<ChatSession>();
  /** Nome de quem está do outro lado, mostrado no topo da conversa. */
  readonly heading = input<string | null>(null);
  readonly emptyText = input('');

  readonly Sender = ChatSender;
  readonly Rating = AiFeedbackRating;
  readonly maxLength = CHAT_MESSAGE_MAX_LENGTH;

  readonly draft = signal('');
  readonly editing = signal<ChatMessageItem | null>(null);
  readonly remaining = computed(() => this.maxLength - this.draft().length);
  readonly showCounter = computed(() => this.remaining() <= COUNTER_THRESHOLD);
  readonly canSubmit = computed(() => this.draft().trim().length > 0 && !this.session().sending());

  readonly rows = computed<ChatRow[]>(() => {
    const session = this.session();
    const firstNewKey = session.firstNewKey();
    let previousDay = '';

    return session.items().map(item => {
      const key = chatItemKey(item);
      const day = new Date(item.createdAt).toDateString();
      const opensDay = day !== previousDay;
      previousDay = day;

      return {
        key,
        message: item.kind === 'message' ? item : null,
        feedback: item.kind === 'feedback' ? item : null,
        mine: item.sender === session.me,
        day: opensDay ? dayLabel(item.createdAt) : null,
        firstNew: key === firstNewKey,
      };
    });
  });

  private readonly list = viewChild<ElementRef<HTMLElement>>('list');
  private readonly composer = viewChild<ElementRef<HTMLTextAreaElement>>('composer');

  /** No celular o Enter quebra linha (o teclado tem o botão de enviar). */
  readonly #finePointer = typeof matchMedia === 'function' && matchMedia('(pointer: fine)').matches;
  #stickToBottom = true;
  #forceScroll = false;
  #initialScrollDone = false;
  #renderedCount = 0;

  constructor() {
    afterRenderEffect(() => {
      const count = this.rows().length;
      const loading = this.session().loading();
      const list = this.list()?.nativeElement;
      if (!list || loading) {
        return;
      }

      // Ao abrir, a conversa começa no primeiro item novo, ou no fim.
      if (!this.#initialScrollDone) {
        this.#initialScrollDone = true;
        this.#renderedCount = count;
        const marker = list.querySelector<HTMLElement>('.new-separator');
        if (marker) {
          list.scrollTop = marker.offsetTop - 8;
        } else {
          list.scrollTop = list.scrollHeight;
        }
        return;
      }

      // Chegou item novo: acompanha só se a pessoa já estava no fim, para não
      // tirar do lugar quem está relendo a conversa mais acima.
      if (count !== this.#renderedCount) {
        if (this.#stickToBottom || this.#forceScroll) {
          list.scrollTop = list.scrollHeight;
        }
        this.#forceScroll = false;
        this.#renderedCount = count;
      }
    });
  }

  onScroll(): void {
    const list = this.list()?.nativeElement;
    if (list) {
      this.#stickToBottom = list.scrollHeight - list.scrollTop - list.clientHeight < STICK_THRESHOLD_PX;
    }
  }

  onEnter(event: Event): void {
    const keyboard = event as KeyboardEvent;
    if (!this.#finePointer || keyboard.shiftKey || keyboard.isComposing) {
      return;
    }

    keyboard.preventDefault();
    void this.submit();
  }

  async submit(): Promise<void> {
    const text = this.draft().trim();
    if (!text || this.session().sending()) {
      return;
    }

    const editing = this.editing();
    const ok = editing
      ? await this.session().edit(editing.id, text)
      : await this.session().send(text);

    if (!ok) {
      return;
    }

    this.draft.set('');
    this.editing.set(null);
    // Quem acabou de enviar quer ver a própria mensagem, esteja onde estiver.
    this.#forceScroll = !editing;
  }

  startEdit(message: ChatMessageItem): void {
    this.editing.set(message);
    this.draft.set(message.text);
    this.composer()?.nativeElement.focus();
  }

  cancelEdit(): void {
    this.editing.set(null);
    this.draft.set('');
  }

  confirmRemove(message: ChatMessageItem): void {
    this.#dialog
      .open<ConfirmationDialogComponent, ConfirmationDialogData, boolean>(ConfirmationDialogComponent, {
        data: {
          title: 'Excluir mensagem',
          message: 'A mensagem some da conversa para os dois. Não dá para desfazer.',
          confirmText: 'Excluir',
        },
      })
      .afterClosed()
      .subscribe(confirmed => {
        if (!confirmed) {
          return;
        }
        if (this.editing()?.id === message.id) {
          this.cancelEdit();
        }
        void this.session().remove(message.id);
      });
  }

  feedbackTitle(): string {
    return this.session().me === ChatSender.Patient
      ? 'Seu nutricionista comentou uma resposta da IA'
      : 'Você comentou uma resposta da IA';
  }

  ratingLabel(rating: AiFeedbackRating): string {
    const patient = this.session().me === ChatSender.Patient;
    if (rating === AiFeedbackRating.Like) {
      return patient ? 'Seu nutricionista concordou com esta resposta' : 'Você concordou com esta resposta';
    }
    return patient ? 'Seu nutricionista discordou desta resposta' : 'Você discordou desta resposta';
  }
}

function dayLabel(iso: string): string {
  const date = new Date(iso);
  const today = new Date();
  const yesterday = new Date(today);
  yesterday.setDate(today.getDate() - 1);

  if (date.toDateString() === today.toDateString()) {
    return 'Hoje';
  }
  if (date.toDateString() === yesterday.toDateString()) {
    return 'Ontem';
  }
  return date.toLocaleDateString('pt-BR');
}
