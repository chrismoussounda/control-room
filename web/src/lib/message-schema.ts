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
