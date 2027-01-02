import { z } from "zod";
import { subagentSchema } from "./subagent-schema";

export const sessionSchema = z.object({
  profile: z.string(),
  pid: z.number(),
  id: z.string(),
  name: z.string(),
  cwd: z.string(),
  status: z.string(),
  waitingFor: z.string().optional(),
  startedAt: z.coerce.date(),
  statusSince: z.coerce.date(),
  contextTokens: z.number(),
  terminalId: z.string().optional(),
  checkout: z
    .object({
      root: z.string(),
      branch: z.string().optional(),
      repository: z.string().optional(),
    })
    .optional(),
  subagents: z.array(subagentSchema).optional(),
});

export const sessionsResponseSchema = z.object({
  sessions: z.array(sessionSchema),
});

export type Session = z.infer<typeof sessionSchema>;
