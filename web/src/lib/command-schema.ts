import { z } from "zod";

const commandSchema = z.object({
  name: z.string(),
  description: z.string().optional(),
  arguments: z.string().optional(),
});

export type Command = z.infer<typeof commandSchema>;

export const commandsResponseSchema = z.object({
  commands: z.array(commandSchema),
});
