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

export const controlMessageSchema = z.discriminatedUnion("type", [
  z.object({ type: z.literal("replay"), answer: z.boolean() }),
  z.object({ type: z.literal("ready"), answers: z.boolean() }),
  z.object({ type: z.literal("answers"), value: z.boolean() }),
  z.object({ type: z.literal("exit"), code: z.number() }),
]);

export type ControlMessage = z.infer<typeof controlMessageSchema>;

export type Terminal = z.infer<typeof terminalSchema>;

export type TerminalRequest =
  | { kind: "shell"; cwd: string }
  | { kind: "claude"; profile: string; cwd: string };
