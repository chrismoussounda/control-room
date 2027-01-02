import { z } from "zod";

const exchangeSchema = z.object({
  id: z.string(),
  question: z.string(),
  state: z.enum(["answering", "done", "failed"]),
  answer: z.string(),
});

export const asideSchema = z.object({ exchanges: z.array(exchangeSchema) });

export type AsideExchange = z.infer<typeof exchangeSchema>;

export function asideTyped(draft: string): string | undefined {
  const found = /^\/btw(?:\s+(.*))?$/s.exec(draft.trim());
  return found ? (found[1] ?? "") : undefined;
}
