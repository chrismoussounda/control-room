import type { Command } from "./command-schema";

export function commandTyped(draft: string): string | undefined {
  return /^\/(\S*)$/.exec(draft)?.[1].toLowerCase();
}

export const isCommand = (text: string) => /^\/[\w:-]+(\s|$)/.test(text.trim());

export function matchingCommands(all: Command[], typed: string): Command[] {
  const rank = ({ name }: Command) => {
    const lower = name.toLowerCase();
    if (lower.startsWith(typed)) return 0;
    if (lower.split(/[:-]/).some((word) => word.startsWith(typed))) return 1;
    return lower.includes(typed) ? 2 : 3;
  };
  return all
    .map((command) => ({ command, rank: rank(command) }))
    .filter((one) => one.rank < 3)
    .sort((a, b) => a.rank - b.rank)
    .map((one) => one.command);
}
