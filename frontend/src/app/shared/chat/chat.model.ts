import { AiHistoryEntry } from '../ai-history.model';

/** Quem escreveu. O feedback sobre a IA vem sempre do nutricionista. */
export enum ChatSender {
  Patient = 1,
  Nutritionist = 2,
}

interface ChatItemBase {
  /** Único só dentro do `kind`: use `chatItemKey` como chave. */
  id: number;
  /** Mensagem: quando foi enviada. Feedback: a última edição dele. */
  createdAt: string;
  sender: ChatSender;
  /**
   * Relativo a quem está vendo: algo que chegou do outro lado e ainda não foi
   * lido. Nunca diz a quem enviou se o outro leu.
   */
  unread?: boolean;
}

export interface ChatMessageItem extends ChatItemBase {
  kind: 'message';
  text: string;
  edited?: boolean;
}

/** Feedback que o nutricionista deu na aba Histórico de IA, mostrado na conversa. */
export interface ChatFeedbackItem extends ChatItemBase {
  kind: 'feedback';
  entry: AiHistoryEntry;
}

export type ChatItem = ChatMessageItem | ChatFeedbackItem;

/** Badge do chat. Para o nutricionista `hasNutritionist` é sempre true. */
export interface ChatUnread {
  hasNutritionist: boolean;
  unreadCount: number;
}

export const CHAT_MESSAGE_MAX_LENGTH = 2000;

export function chatItemKey(item: ChatItem): string {
  return `${item.kind}-${item.id}`;
}
