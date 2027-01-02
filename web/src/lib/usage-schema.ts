import { z } from "zod";

const windowSchema = z.object({ used: z.number(), resetsAt: z.coerce.date() });

export const usageSchema = z.object({
  profile: z.string(),
  model: z.string().default(""),
  effort: z.string().default(""),
  tokens: z.number(),
  window: z.number(),
  handoffAt: z.number().default(0),
  cacheUntil: z.coerce.date().optional(),
  at: z.coerce.date(),
  limits: z
    .object({
      fiveHour: windowSchema.optional(),
      sevenDay: windowSchema.optional(),
    })
    .default({}),
});

export type Usage = z.infer<typeof usageSchema>;
