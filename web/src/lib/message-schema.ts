import { z } from "zod";

const questionSchema = z.object({
  question: z.string(),
  options: z.array(z.string()),
  multiSelect: z.boolean().default(false),
});

export const messageSchema = z.object({
  id: z.string(),
  kind: z.string(),
  at: z.coerce.date(),
  text: z.string().default(""),
  cut: z.boolean().default(false),
  // Asked for alone: if it is cut all the same, there is no more to ask for.
  whole: z.boolean().default(false),
  images: z.number().default(0),
  toolId: z.string().optional(),
  tool: z.string().optional(),
  summary: z.string().default(""),
  questions: z.array(questionSchema).default([]),
  answers: z.record(z.string(), z.string()).default({}),
  error: z.boolean().default(false),
  input: z.array(z.object({ name: z.string(), value: z.string() })).default([]),
  todos: z
    .array(z.object({ content: z.string(), status: z.string() }))
    .default([]),
  patch: z
    .array(
      z.object({
        oldStart: z.number(),
        newStart: z.number(),
        lines: z.array(z.string()),
      }),
    )
    .default([]),
  opensTurn: z.boolean().default(false),
  response: z.string().default(""),
  tokens: z.number().default(0),
  durationMs: z.number().default(0),
});

const turnSchema = z.object({
  startedAt: z.coerce.date(),
  tokens: z.number(),
  response: z.string().default(""),
});

export const messagePageSchema = z.object({
  transcript: z.string(),
  from: z.number(),
  to: z.number(),
  reset: z.boolean(),
  messages: z.array(messageSchema),
  turn: turnSchema.optional(),
});

export type Message = z.infer<typeof messageSchema>;
export type Question = z.infer<typeof questionSchema>;
export type Turn = z.infer<typeof turnSchema>;
export type MessagePage = z.infer<typeof messagePageSchema>;
