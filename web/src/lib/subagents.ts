import type { Subagent, SubagentReport } from "./subagent-schema";

// The live list of sessions tells which ones run sooner than the list asked for from time to time.
export function withRunning(
  known: SubagentReport[],
  running: Subagent[],
): SubagentReport[] {
  const runs = new Set(running.map(({ id }) => id));
  const started = running
    .filter((one) => !known.some(({ id }) => id === one.id))
    .map((one): SubagentReport => ({
      ...one,
      state: "running",
      lastAt: one.startedAt,
    }));
  return [
    ...started.reverse(),
    ...known.map((one): SubagentReport => {
      if (runs.has(one.id)) return { ...one, state: "running" };
      return one.state === "running" ? { ...one, state: "finished" } : one;
    }),
  ];
}
