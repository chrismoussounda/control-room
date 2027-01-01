import { z } from "zod";

// Empty while something covers the line where Claude Code shows it.
export const modeResponseSchema = z.object({
  mode: z.enum(["", "manual", "edits", "plan", "auto", "bypass"]).catch(""),
});

export type Mode = z.infer<typeof modeResponseSchema>["mode"];
