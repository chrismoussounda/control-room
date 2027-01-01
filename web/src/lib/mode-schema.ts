import { z } from "zod";

export const modeResponseSchema = z.object({
  mode: z.enum(["", "manual", "edits", "plan", "auto", "bypass"]).catch(""),
});

export type Mode = z.infer<typeof modeResponseSchema>["mode"];
