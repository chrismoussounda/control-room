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

const limitSchema = z.object({ used: z.number(), resetsAt: z.coerce.date() });

export const profilesResponseSchema = z.object({
  profiles: z.array(z.string()),
  // An older agent sends the names alone, or without working and signedOut.
  limits: z
    .record(
      z.string(),
      z.object({
        fiveHour: limitSchema.optional(),
        sevenDay: limitSchema.optional(),
      }),
    )
    .default({}),
  best: z.string().optional(),
  working: z.record(z.string(), z.number()).default({}),
  signedOut: z.array(z.string()).default([]),
});

export const controlMessageSchema = z.discriminatedUnion("type", [
  z.object({ type: z.literal("replay"), answer: z.boolean() }),
  z.object({ type: z.literal("ready"), answers: z.boolean() }),
  z.object({ type: z.literal("answers"), value: z.boolean() }),
  z.object({ type: z.literal("exit"), code: z.number() }),
]);

export type ControlMessage = z.infer<typeof controlMessageSchema>;

export type Profiles = z.infer<typeof profilesResponseSchema>;

export type Terminal = z.infer<typeof terminalSchema>;

export type TerminalRequest =
  | { kind: "shell"; cwd: string }
  | { kind: "claude"; profile: string; cwd: string };
