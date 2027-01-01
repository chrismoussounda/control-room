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

export type FileEntry = z.infer<typeof entrySchema>;
export type FileList = z.infer<typeof filesSchema>;
