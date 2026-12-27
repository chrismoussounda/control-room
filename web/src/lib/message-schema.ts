import { z } from "zod";

export const messageSchema = z.object({
  id: z.string(),
  kind: z.string(),
  at: z.coerce.date(),
  text: z.string().default(""),
  cut: z.boolean().default(false),
  images: z.number().default(0),
  toolId: z.string().optional(),
  tool: z.string().optional(),
  summary: z.string().default(""),
  questions: z
    .array(z.object({ question: z.string(), options: z.array(z.string()) }))
    .default([]),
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
});

export const messagePageSchema = z.object({
  transcript: z.string(),
  from: z.number(),
  to: z.number(),
  reset: z.boolean(),
  messages: z.array(messageSchema),
});

export type Message = z.infer<typeof messageSchema>;
export type MessagePage = z.infer<typeof messagePageSchema>;
