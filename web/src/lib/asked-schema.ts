import { z } from "zod";

const askedQuestionSchema = z.object({
  question: z.string(),
  header: z.string().optional(),
  options: z.array(
    z.object({ label: z.string(), description: z.string().optional() }),
  ),
  multiSelect: z.boolean().default(false),
});

export const askedSchema = z.object({
  id: z.string(),
  questions: z.array(askedQuestionSchema).min(1),
});

export type AskedQuestion = z.infer<typeof askedQuestionSchema>;
export type Asked = z.infer<typeof askedSchema>;

export interface Choice {
  picked: string[];
  own: string;
}

export const noChoice: Choice = { picked: [], own: "" };

export function answerOf({ options }: AskedQuestion, choice: Choice): string {
  const labels = options
    .map(({ label }) => label)
    .filter((label) => choice.picked.includes(label));
  return [...labels, choice.own.trim()].filter(Boolean).join(", ");
}
