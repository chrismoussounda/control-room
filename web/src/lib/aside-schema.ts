import { z } from "zod";

export const asideSchema = z.object({
  state: z.enum(["answering", "done", "stopped"]),
  answer: z.string(),
});

export type Aside = z.infer<typeof asideSchema>;

export interface AsideExchange {
  id: number;
  question: string;
  state: Aside["state"] | "failed";
  answer: string;
}

export function asideTyped(draft: string): string | undefined {
  const found = /^\/btw(?:\s+(.*))?$/s.exec(draft.trim());
  return found ? (found[1] ?? "") : undefined;
}
