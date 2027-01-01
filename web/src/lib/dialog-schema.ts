import { z } from "zod";

export const openDialogSchema = z.object({
  text: z.string(),
  options: z
    .array(z.object({ label: z.string(), about: z.string().optional() }))
    .min(1),
  since: z.coerce.date(),
});

export type OpenDialog = z.infer<typeof openDialogSchema>;
