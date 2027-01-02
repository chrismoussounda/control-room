import { z } from "zod";

const approvalSchema = z.object({
  id: z.string(),
  action: z.enum(["push", "pr", "merge", "admin", "action"]),
  project: z.string(),
  branch: z.string(),
  commit: z.string(),
  base: z.string(),
  title: z.string(),
  askedAt: z.coerce.date(),
  // An older agent does not tell.
  passkey: z.boolean().default(false),
});

export const approvalsSchema = z.object({
  approvals: z.array(approvalSchema),
});

export const wholeApprovalSchema = approvalSchema.extend({
  body: z.string(),
  command: z.string().default(""),
  checks: z.string(),
  seal: z.string().default(""),
  folder: z.string().default(""),
  commitCount: z.number(),
  fileCount: z.number(),
  replaces: z.number(),
  commits: z.array(z.object({ hash: z.string(), subject: z.string() })),
  diff: z.object({ text: z.string(), cut: z.boolean().default(false) }),
});

export type Approval = z.infer<typeof approvalSchema>;
export type WholeApproval = z.infer<typeof wholeApprovalSchema>;
