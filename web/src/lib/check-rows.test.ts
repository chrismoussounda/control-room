import { expect, it } from "vitest";
import { checkRows } from "./check-rows";
import type { Check } from "./check-schema";

const check = (
  name: string,
  commit: string,
  state: Check["state"],
  light = true,
): Check => ({ name, commit, state, light, tookMs: 0 });

it("groups a light check that passed everywhere and names each commit where another did not", () => {
  const checks = [
    check("vet", "c1", "passed"),
    check("types", "c1", "passed"),
    check("vet", "c2", "passed"),
    check("types", "c2", "failed"),
    check("types", "c3", ""),
    check("race", "c3", "passed", false),
  ];
  expect(checkRows(checks)).toEqual([
    { kind: "all", name: "vet", commits: 2 },
    { kind: "one", at: 3, check: checks[3] },
    { kind: "one", at: 4, check: checks[4] },
    { kind: "one", at: 5, check: checks[5] },
  ]);
});
