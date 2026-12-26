import { z } from "zod";

export const journalEntrySchema = z.object({
  id: z.number(),
  at: z.coerce.date(),
  kind: z.string(),
  machine: z.string(),
  detail: z.string(),
});

export const journalResponseSchema = z.object({
  entries: z.array(journalEntrySchema),
});

export type JournalEntry = z.infer<typeof journalEntrySchema>;
