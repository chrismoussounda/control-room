import { z } from "zod";

export const busySchema = z.object({
  busy: z.boolean(),
  since: z.coerce.date().optional(),
});

export const absenceSchema = z.object({
  entries: z.array(
    z.object({
      at: z.coerce.date(),
      kind: z.string(),
      session: z.string(),
      cwd: z.string(),
      detail: z.string(),
    }),
  ),
});

export type AbsenceEntry = z.infer<typeof absenceSchema>["entries"][number];
export type Busy = z.infer<typeof busySchema>;
