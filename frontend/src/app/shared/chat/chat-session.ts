import { DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { firstValueFrom, Observable } from 'rxjs';

import { SnackbarService } from '../snackbar.service';
import { chatStream } from './chat-stream';
import { ChatItem, chatItemKey, ChatSender } from './chat.model';
import { ChatService } from './chat.service';

export interface ChatSessionConfig {
  /** Base das rotas deste lado (ver `ChatService`). */
  base: string;
  me: ChatSender;
  /** Chamado depois que o servidor confirmou a leitura (ex.: zerar o badge). */
  onRead?: () => void;
}

/**
 * Estado de uma conversa aberta, igual para os dois lados.
 *
 * O servidor só avisa que algo mudou; a sessão recarrega a timeline inteira.
 * Assim criar, editar, excluir e o feedback sobre a IA seguem o mesmo caminho,
 * e uma reconexão recupera o que passou. Nada é otimista: a tela só mostra o
 * que o servidor confirmou.
 */
export class ChatSession {
  readonly items = signal<ChatItem[]>([]);
  readonly loading = signal(true);
  readonly sending = signal(false);
  /** Primeiro item não lido ao abrir: onde fica o separador "Novas". */
  readonly firstNewKey = signal<string | null>(null);

  readonly #chat: ChatService;
  readonly #snackbar: SnackbarService;
  readonly #config: ChatSessionConfig;
  /** Incrementa a cada carga, para uma resposta antiga não sobrescrever uma nova. */
  #loadSeq = 0;

  constructor(chat: ChatService, snackbar: SnackbarService, config: ChatSessionConfig) {
    this.#chat = chat;
    this.#snackbar = snackbar;
    this.#config = config;
  }

  get me(): ChatSender {
    return this.#config.me;
  }

  load(): void {
    const seq = ++this.#loadSeq;
    const initial = this.loading();

    this.#chat.list(this.#config.base).subscribe({
      next: items => {
        if (seq !== this.#loadSeq) {
          return;
        }

        this.items.set(items);
        if (initial) {
          const firstNew = items.find(item => item.unread);
          this.firstNewKey.set(firstNew ? chatItemKey(firstNew) : null);
        }
        this.loading.set(false);

        if (items.some(item => item.unread)) {
          this.#markRead();
        }
      },
      error: () => {
        if (seq !== this.#loadSeq) {
          return;
        }
        if (initial) {
          this.#snackbar.open('Erro ao carregar a conversa');
        }
        this.loading.set(false);
      },
    });
  }

  send(text: string): Promise<boolean> {
    return this.#mutate(this.#chat.send(this.#config.base, text), 'Erro ao enviar a mensagem');
  }

  edit(messageId: number, text: string): Promise<boolean> {
    return this.#mutate(this.#chat.edit(this.#config.base, messageId, text), 'Erro ao editar a mensagem');
  }

  remove(messageId: number): Promise<boolean> {
    return this.#mutate(this.#chat.remove(this.#config.base, messageId), 'Erro ao excluir a mensagem');
  }

  /**
   * Resolve true quando o servidor confirmou. A recarga vem logo em seguida,
   * pelo próprio pedido e pelo aviso do stream; as duas são idempotentes.
   */
  async #mutate(request: Observable<unknown>, errorMessage: string): Promise<boolean> {
    this.sending.set(true);
    try {
      await firstValueFrom(request, { defaultValue: null });
      this.load();
      return true;
    } catch {
      this.#snackbar.open(errorMessage);
      return false;
    } finally {
      this.sending.set(false);
    }
  }

  #markRead(): void {
    this.#chat.markRead(this.#config.base).subscribe({
      next: () => this.#config.onRead?.(),
      error: () => {
        // Sem aviso: o item continua não lido e a próxima carga tenta de novo.
      },
    });
  }
}

/**
 * Cria a sessão no contexto de injeção do componente, já com a timeline
 * carregando e o stream aberto até o componente ser destruído.
 */
export function injectChatSession(config: ChatSessionConfig): ChatSession {
  const chat = inject(ChatService);
  const session = new ChatSession(chat, inject(SnackbarService), config);

  session.load();

  // Toda abertura recarrega, inclusive a primeira: fecha a janela entre a carga
  // inicial e a assinatura, em que uma mensagem passaria sem aviso.
  chatStream(chat.streamUrl(config.base))
    .pipe(takeUntilDestroyed(inject(DestroyRef)))
    .subscribe(() => session.load());

  return session;
}
