import { Observable } from 'rxjs';

/**
 * `open`: a conexão abriu (inclusive numa reconexão).
 * `changed`: a conversa mudou do lado do servidor.
 *
 * Nos dois casos quem assina recarrega a timeline: o evento não traz dados, e a
 * reconexão precisa recuperar o que passou enquanto a conexão estava caída.
 */
export type ChatStreamEvent = 'open' | 'changed';

/** Espera entre tentativas quando o navegador desiste de reconectar sozinho. */
const RETRY_DELAYS_MS = [2000, 5000, 10000, 30000];

/**
 * EventSource como Observable: o unsubscribe fecha a conexão e cancela qualquer
 * tentativa pendente, então o `takeUntilDestroyed` de quem assina basta para não
 * deixar conexão aberta ao sair da tela.
 *
 * O navegador reconecta sozinho em queda de rede e erro 5xx, mas em 401/404 ele
 * fecha (readyState CLOSED) e fica assim — daí o backoff manual.
 *
 * Os listeners usam `addEventListener`, que o zone.js intercepta: os callbacks
 * rodam na zona do Angular e disparam a detecção de mudanças.
 */
export function chatStream(url: string): Observable<ChatStreamEvent> {
  return new Observable<ChatStreamEvent>(subscriber => {
    let source: EventSource | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let attempt = 0;
    let closed = false;

    const connect = (): void => {
      source = new EventSource(url, { withCredentials: true });

      source.addEventListener('open', () => {
        attempt = 0;
        subscriber.next('open');
      });

      source.addEventListener('changed', () => subscriber.next('changed'));

      source.addEventListener('error', () => {
        // CONNECTING: o próprio navegador está tentando de novo.
        if (closed || source?.readyState !== EventSource.CLOSED) {
          return;
        }

        source.close();
        const delay = RETRY_DELAYS_MS[Math.min(attempt, RETRY_DELAYS_MS.length - 1)];
        attempt++;
        retryTimer = setTimeout(connect, delay);
      });
    };

    connect();

    return () => {
      closed = true;
      if (retryTimer) {
        clearTimeout(retryTimer);
      }
      source?.close();
    };
  });
}
