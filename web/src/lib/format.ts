export type Since =
  | { unit: "unknown" }
  | { unit: "now" }
  | { unit: "minutes"; minutes: number }
  | { unit: "hours"; hours: number; minutes: number }
  | { unit: "days"; days: number };

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

export function since(now: Date, from: Date): Since {
  if (from.getTime() <= 0) return { unit: "unknown" };
  const elapsed = now.getTime() - from.getTime();
  if (elapsed < minute) return { unit: "now" };
  if (elapsed < hour)
    return { unit: "minutes", minutes: Math.floor(elapsed / minute) };
  if (elapsed < day)
    return {
      unit: "hours",
      hours: Math.floor(elapsed / hour),
      minutes: Math.floor((elapsed % hour) / minute),
    };
  return { unit: "days", days: Math.floor(elapsed / day) };
}

export function thousands(tokens: number): number | null {
  return tokens > 0 ? Math.round(tokens / 1000) : null;
}

export function folderName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts.at(-1) ?? path;
}
