import { expect, it } from "vitest";
import { shortText } from "./short-text";

it("keeps a short text as it is", () => {
  expect(shortText("web tests")).toBe("web tests");
});

it("puts lines together and cuts what is too long", () => {
  expect(shortText("pnpm\n  test")).toBe("pnpm test");
  expect(shortText("é".repeat(81))).toBe(`${"é".repeat(80)}…`);
});
