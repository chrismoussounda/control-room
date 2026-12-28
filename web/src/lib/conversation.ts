import type { Message, MessagePage } from "./message-schema";

export type Conversation = Omit<MessagePage, "reset">;

export type ConversationEntry = { message: Message; result?: Message };

export function withNewer(
  held: Conversation | undefined,
  page: MessagePage,
): Conversation {
  if (!held || page.reset) return page;
  if (
    page.transcript !== held.transcript ||
    page.from !== held.to ||
    page.to === held.to
  )
    return held;
  return {
    ...held,
    to: page.to,
    messages: [...held.messages, ...page.messages],
  };
}

export function withOlder(
  held: Conversation | undefined,
  page: MessagePage,
): Conversation {
  if (!held || page.reset) return page;
  if (page.transcript !== held.transcript || page.to !== held.from) return held;
  return {
    ...held,
    from: page.from,
    turn: page.turn,
    messages: [...page.messages, ...held.messages],
  };
}

export function withWhole(held: Conversation, whole: Message): Conversation {
  return {
    ...held,
    messages: held.messages.map((message) =>
      message.id === whole.id ? whole : message,
    ),
  };
}

const hidden = ["result", "thinking", "prompt"];

// A result is shown with its call; one whose call is on an older page waits for that page.
export function conversationEntries(messages: Message[]): ConversationEntry[] {
  const results = new Map(
    messages
      .filter((message) => message.kind === "result")
      .map((message) => [message.toolId, message]),
  );
  return messages
    .filter(({ kind }) => !hidden.includes(kind))
    .map((message) => ({
      message,
      result: message.kind === "tool" ? results.get(message.toolId) : undefined,
    }));
}
