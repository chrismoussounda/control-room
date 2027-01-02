import { z } from "zod";

const repositorySchema = z.object({
  folder: z.string().default(""),
  name: z.string().default(""),
  branch: z.string().default(""),
  // Not told for a branch that follows none.
  unpushed: z.number().optional(),
});

const projectSchema = z.object({
  name: z.string(),
  folder: z.string(),
  handoffAt: z.coerce.date(),
  repositories: z.array(repositorySchema),
});

export const projectsResponseSchema = z.object({
  projects: z.array(projectSchema),
});

const pullSchema = z.object({
  repository: z.string(),
  number: z.number(),
  title: z.string(),
  url: z.url({ protocol: /^https$/ }),
  draft: z.boolean().default(false),
  checks: z.enum(["passed", "failed", "running"]).optional(),
});

export const pullsResponseSchema = z.object({ pulls: z.array(pullSchema) });

export const handoffSchema = z.object({
  file: z.string(),
  at: z.coerce.date(),
  current: z.object({ title: z.string(), text: z.string() }),
  whole: z.string(),
});

const pastConversationSchema = z.object({
  id: z.string(),
  title: z.string(),
  at: z.coerce.date(),
  tokens: z.number(),
  advice: z.object({ profile: z.string().optional(), handOver: z.boolean() }),
});

export const pastConversationsSchema = z.object({
  conversations: z.array(pastConversationSchema),
});

export type PastConversation = z.infer<typeof pastConversationSchema>;
export type Project = z.infer<typeof projectSchema>;
export type ProjectRepository = z.infer<typeof repositorySchema>;
export type Pull = z.infer<typeof pullSchema>;
export type Handoff = z.infer<typeof handoffSchema>;
