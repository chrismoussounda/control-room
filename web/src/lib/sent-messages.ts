import type { Message } from "./message-schema";

export type SentMessage = {
  id: number;
  text: string;
  sentAt: number;
  // The last message shown when this one was sent.
  after?: string;
  accepted: boolean;
};

const plain = (text: string) => text.replace(/\s+/g, " ").trim();

const isWritten = (sent: SentMessage, message: Message) => {
  const [said, wrote] = [plain(sent.text), plain(message.text)];
  return message.cut
    ? wrote !== "" && said.startsWith(wrote.replace(/…$/, "").trim())
    : said === wrote;
};

// The clocks of the phone and of the machine are not quite the same.
const clocksApart = 60_000;

// Those that the conversation does not show yet.
export function unwritten(
  sent: SentMessage[],
  messages: Message[],
): SentMessage[] {
  let last: string | undefined;
  return sent.flatMap((one) => {
    const known = [last, one.after].map((after) =>
      messages.findIndex(({ id }) => id === after),
    );
    const from = Math.max(...known);
    const written = messages
      .slice(from + 1)
      .find(
        (message) =>
          message.kind === "user" &&
          (from >= 0 || message.at.getTime() > one.sentAt - clocksApart) &&
          isWritten(one, message),
      );
    if (written) {
      last = written.id;
      return [];
    }
    // The next look must not take the same written message for this one.
    return [last ? { ...one, after: last } : one];
  });
}
