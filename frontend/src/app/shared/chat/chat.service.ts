import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { ChatItem, ChatMessageItem, ChatUnread } from './chat.model';

/**
 * Chamadas do chat. As rotas dos dois lados têm a mesma forma e só mudam na
 * base — `/user/chat` para o paciente e `/nutritionist/patients/:id/chat` para
 * o nutricionista —, então todo método recebe a base em vez de existir em dobro.
 */
@Injectable({
  providedIn: 'root',
})
export class ChatService {
  readonly #httpClient = inject(HttpClient);

  readonly patientBase = `${environment.apiBaseUrl}/user/chat`;

  nutritionistBase(patientId: number): string {
    return `${environment.apiBaseUrl}/nutritionist/patients/${patientId}/chat`;
  }

  list(base: string): Observable<ChatItem[]> {
    return this.#httpClient.get<ChatItem[]>(base);
  }

  send(base: string, text: string): Observable<ChatMessageItem> {
    return this.#httpClient.post<ChatMessageItem>(`${base}/messages`, { text });
  }

  edit(base: string, messageId: number, text: string): Observable<ChatMessageItem> {
    return this.#httpClient.put<ChatMessageItem>(`${base}/messages/${messageId}`, { text });
  }

  remove(base: string, messageId: number): Observable<void> {
    return this.#httpClient.delete<void>(`${base}/messages/${messageId}`);
  }

  /** Marca como lido tudo o que este lado recebeu. Abrir a conversa basta. */
  markRead(base: string): Observable<void> {
    return this.#httpClient.post<void>(`${base}/read`, {});
  }

  unread(base: string): Observable<ChatUnread> {
    return this.#httpClient.get<ChatUnread>(`${base}/unread`);
  }

  /** URL do EventSource; o cookie de sessão vai junto (`withCredentials`). */
  streamUrl(base: string): string {
    return `${base}/stream`;
  }
}
