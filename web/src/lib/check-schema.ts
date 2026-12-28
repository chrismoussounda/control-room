import { z } from "zod";

const checkSchema = z.object({
  commit: z.string(),
  name: z.string(),
  light: z.boolean(),
  state: z.enum(["", "running", "passed", "failed", "cut"]),
  tookMs: z.number(),
});

export const checksSchema = z.object({ checks: z.array(checkSchema) });
export const checkLogSchema = z.object({ text: z.string(), cut: z.boolean() });

export type Check = z.infer<typeof checkSchema>;
export type CheckLog = z.infer<typeof checkLogSchema>;
