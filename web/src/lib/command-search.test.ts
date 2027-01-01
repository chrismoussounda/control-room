import { expect, it } from "vitest";
import { commandTyped, matchingCommands } from "./command-search";

it("takes only a command being typed", () => {
  expect(commandTyped("/")).toBe("");
  expect(commandTyped("/Com")).toBe("com");
  for (const draft of ["", "com", "/compact now", "see /com", "/a\n"])
    expect(commandTyped(draft)).toBeUndefined();
});

it("puts the names that begin with it first", () => {
  const all = ["decompose", "atlassian:compare", "compact", "clear"].map(
    (name) => ({ name }),
  );
  expect(matchingCommands(all, "com").map(({ name }) => name)).toEqual([
    "compact",
    "atlassian:compare",
    "decompose",
  ]);
  expect(matchingCommands(all, "")).toHaveLength(4);
});
