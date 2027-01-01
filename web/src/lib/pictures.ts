import type { ConversationEntry } from "./conversation";

export type PicturePlace = { message: string; index: number };

export function picturesOf(entries: ConversationEntry[]): PicturePlace[] {
  return entries.flatMap(({ message, result }) => {
    const holder = message.kind === "tool" ? result : message;
    return Array.from({ length: holder?.images ?? 0 }, (_, index) => ({
      message: holder!.id,
      index,
    }));
  });
}
