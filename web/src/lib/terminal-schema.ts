import { z } from "zod";

export const terminalSchema = z.object({
  id: z.string(),
  title: z.string(),
  startedAt: z.coerce.date(),
  exited: z.boolean(),
  exitCode: z.number(),
});

export const terminalsResponseSchema = z.object({
  terminals: z.array(terminalSchema),
});

export const profilesResponseSchema = z.object({
  profiles: z.array(z.string()),
});

export const exitMessageSchema = z.object({
  type: z.literal("exit"),
  code: z.number(),
});

export const readyMessageSchema = z.object({ type: z.literal("ready") });

export type Terminal = z.infer<typeof terminalSchema>;

export type TerminalRequest =
  | { kind: "shell"; cwd: string }
  | { kind: "claude"; profile: string; cwd: string };
