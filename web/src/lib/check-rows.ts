import type { Check } from "./check-schema";

export type CheckRow =
  | { kind: "all"; name: string; commits: number }
  | { kind: "one"; at: number; check: Check };

// A light check that passed on every commit takes one row: what is wrong must not be lost among them.
export function checkRows(checks: Check[]): CheckRow[] {
  const rows: CheckRow[] = [];
  const grouped = new Set<string>();
  checks.forEach((check, at) => {
    if (!check.light) {
      rows.push({ kind: "one", at, check });
      return;
    }
    const same = checks.filter(
      (other) => other.light && other.name === check.name,
    );
    if (same.some((other) => other.state !== "passed")) {
      if (check.state !== "passed") rows.push({ kind: "one", at, check });
    } else if (!grouped.has(check.name)) {
      grouped.add(check.name);
      rows.push({ kind: "all", name: check.name, commits: same.length });
    }
  });
  return rows;
}
