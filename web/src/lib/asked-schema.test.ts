import { expect, it } from "vitest";
import { answerOf, askedSchema, noChoice } from "./asked-schema";

it("gives the labels in the order of the question, then the user's own words", () => {
  const [question] = askedSchema.parse({
    id: "q",
    questions: [
      { question: "Sizes?", options: [{ label: "S" }, { label: "M" }] },
    ],
  }).questions;
  expect(answerOf(question, { picked: ["M", "S"], own: " XL " })).toBe(
    "S, M, XL",
  );
  expect(answerOf(question, noChoice)).toBe("");
});
