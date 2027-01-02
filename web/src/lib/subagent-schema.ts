import { z } from "zod";

export const subagentSchema = z.object({
  id: z.string(),
  description: z.string(),
  type: z.string(),
  model: z.string().default(""),
  startedAt: z.coerce.date(),
});

const states = ["running", "finished", "stopped"] as const;

export const subagentReportSchema = subagentSchema.extend({
  state: z.enum(states),
  lastAt: z.coerce.date(),
});

export const subagentsResponseSchema = z.object({
  subagents: z.array(subagentReportSchema),
});

export type Subagent = z.infer<typeof subagentSchema>;
export type SubagentReport = z.infer<typeof subagentReportSchema>;
export type SubagentState = SubagentReport["state"];
