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

export type Duration =
  | { unit: "seconds"; seconds: number }
  | { unit: "minutes"; minutes: number; seconds: number }
  | { unit: "hours"; hours: number; minutes: number };

export function duration(ms: number): Duration {
  const elapsed = Math.max(ms, 0);
  const seconds = Math.floor((elapsed % minute) / 1000);
  if (elapsed < minute) return { unit: "seconds", seconds };
  const minutes = Math.floor((elapsed % hour) / minute);
  if (elapsed < hour) return { unit: "minutes", minutes, seconds };
  return { unit: "hours", hours: Math.floor(elapsed / hour), minutes };
}

export function compactCount(count: number, language: string): string {
  return count.toLocaleString(language, {
    notation: "compact",
    maximumFractionDigits: 1,
  });
}

export type Size = {
  value: string;
  unit: "kilobytes" | "megabytes" | "gigabytes";
};

// In powers of 1024, as Windows counts them.
export function size(bytes: number, language: string): Size {
  if (bytes > 0 && bytes < 1024 ** 2)
    return {
      value: Math.ceil(bytes / 1024).toLocaleString(language),
      unit: "kilobytes",
    };
  const megabytes = Math.round(bytes / 1024 ** 2);
  if (megabytes < 1024)
    return { value: megabytes.toLocaleString(language), unit: "megabytes" };
  const gigabytes = bytes / 1024 ** 3;
  return {
    value: gigabytes.toLocaleString(language, {
      maximumFractionDigits: gigabytes < 100 ? 1 : 0,
    }),
    unit: "gigabytes",
  };
}

export function thousands(tokens: number): number | null {
  return tokens > 0 ? Math.round(tokens / 1000) : null;
}

export function folderName(path: string): string {
  const parts = path.split(/[\\/]/).filter(Boolean);
  return parts.at(-1) ?? path;
}

export function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return "";
  }
}

export function dateTime(date: Date, language: string): string {
  return date.toLocaleString(language, {
    dateStyle: "short",
    timeStyle: "short",
  });
}

export function clockTime(date: Date, language: string): string {
  return date.toLocaleTimeString(language, { timeStyle: "short" });
}

export function dayAndTime(date: Date, language: string): string {
  return date.toLocaleString(language, {
    weekday: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function enrolCommand(hub: string, code: string): string {
  return `agent enrol -hub ${hub} -code ${code}`;
}
