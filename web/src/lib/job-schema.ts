import { z } from "zod";

export const jobsSchema = z.object({
  jobs: z.array(
    z.object({
      id: z.string(),
      what: z.string(),
      memory: z.number(),
      needs: z.array(z.string()),
      running: z.boolean(),
      // An older agent does not tell.
      disk: z.number().default(0),
      first: z.boolean().default(false),
      stoppable: z.boolean().default(false),
      since: z.coerce.date(),
    }),
  ),
});

export type Job = z.infer<typeof jobsSchema>["jobs"][number];
