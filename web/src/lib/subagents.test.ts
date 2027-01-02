import { expect, test } from "vitest";
import type { SubagentReport } from "./subagent-schema";
import { withRunning } from "./subagents";

const at = new Date("2026-12-26T10:00:00Z");
const one = (id: string, state: SubagentReport["state"]): SubagentReport => ({
  id,
  state,
  description: id,
  type: "Explore",
  model: "",
  startedAt: at,
  lastAt: at,
});

test("the live list has the last word on which subagents run", () => {
  const merged = withRunning(
    [
      one("ended", "running"),
      one("resumed", "finished"),
      one("cut", "stopped"),
    ],
    [one("resumed", "running"), one("new", "running")],
  );
  expect(merged.map(({ id, state }) => [id, state])).toEqual([
    ["new", "running"],
    ["ended", "finished"],
    ["resumed", "running"],
    ["cut", "stopped"],
  ]);
});
