import type { PastConversation } from "./project-schema";
import type { Profiles } from "./terminal-schema";

export function resumeProfile(
  { profiles }: PastConversation,
  known: Profiles | undefined,
): string | undefined {
  if (!known) return undefined;
  if (known.best && profiles.includes(known.best)) return known.best;
  return (
    profiles.find((profile) => !known.signedOut.includes(profile)) ??
    profiles.at(0)
  );
}
