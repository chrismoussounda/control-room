import { z } from "zod";

const roomSchema = z.object({ free: z.number(), total: z.number() });

export const loadSchema = z.object({
  memory: roomSchema,
  disk: roomSchema,
  sessions: z.array(
    z.object({ id: z.string(), memory: z.number(), program: z.string() }),
  ),
});

export type MachineLoad = z.infer<typeof loadSchema>;
