import { z } from "zod";

const entrySchema = z.object({
  name: z.string(),
  folder: z.boolean().default(false),
  size: z.number().default(0),
  at: z.coerce.date(),
});

export const filesSchema = z.object({
  entries: z.array(entrySchema),
  cut: z.boolean().default(false),
});

export const searchSchema = z.object({
  matches: z.array(
    z.object({ file: z.string(), line: z.number(), text: z.string() }),
  ),
  cut: z.boolean().default(false),
});

export type SearchResult = z.infer<typeof searchSchema>;
export type FileEntry = z.infer<typeof entrySchema>;
export type FileList = z.infer<typeof filesSchema>;
