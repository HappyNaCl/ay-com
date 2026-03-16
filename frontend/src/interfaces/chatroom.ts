import type { Message } from "./message";

export interface Chatroom {
  id: string;
  name: string;
  picture?: string;
  isPrivate: boolean;
  chats: Message[];
  unread?: number;
}
