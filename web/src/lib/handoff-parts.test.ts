import { expect, it } from "vitest";
import { pagesOf, partsOf, searchParts } from "./handoff-parts";

const text = [
  "# Handoff",
  "intro",
  "## Open now",
  "- ship",
  "```",
  "## not a title",
  "```",
  "## Notes",
  "before",
  "### First",
  "one **deploy**",
  "### Second",
  "two",
].join("\n");

it("cuts a handoff at its titles, not at those in code", () => {
  const parts = partsOf(text);
  expect(parts.map(({ title }) => title)).toEqual(["", "Open now", "Notes"]);
  expect(parts[0].text).toBe("intro");
  expect(parts[1].text).toContain("## not a title");
  expect(parts[2].parts.map(({ title }) => title)).toEqual([
    "",
    "First",
    "Second",
  ]);
});

it("keeps the later titles of the first level", () => {
  const parts = partsOf("# Handoff\n\n## Rules\na\n# Archive\nold");
  expect(parts.map(({ title, text }) => [title, text])).toEqual([
    ["Rules", "a"],
    ["Archive", "old"],
  ]);
});

it("cuts a long text without losing any of it", () => {
  const long = Array.from(
    { length: 40 },
    (_, i) => `- ${i} ${"x".repeat(300)}`,
  ).join("\n");
  const pages = pagesOf(long);
  expect(pages.length).toBeGreaterThan(2);
  expect(pages.join("").trim()).toBe(long);
  expect(pagesOf("short")).toHaveLength(1);
});

it("does not cut inside code", () => {
  const code = `\`\`\`\n${"- x\n\n".repeat(2_000)}\`\`\``;
  expect(pagesOf(code)).toHaveLength(1);
});

it("finds the smallest part that holds a word", () => {
  expect(searchParts(partsOf(text), "DEPLOY")).toEqual([
    { title: "Notes › First", text: "one **deploy**", line: "one deploy" },
  ]);
  expect(searchParts(partsOf(text), "second")[0].title).toBe("Notes › Second");
  expect(searchParts(partsOf(text), "notes")).toHaveLength(3);
  expect(searchParts(partsOf(text), " ")).toEqual([]);
});
