import type { Profiles } from "./terminal-schema";

export type ProfileRoom = {
  profile: string;
  best: boolean;
  fiveHour?: number;
  week?: number;
  fiveHourReset?: Date;
  weekReset?: Date;
  working: number;
};

type Window = NonNullable<Profiles["limits"][string]["fiveHour"]>;

function left(window: Window | undefined): number | undefined {
  return window && Math.max(0, Math.round(100 - window.used));
}

function nextReset(window: Window | undefined, now: Date): Date | undefined {
  return window && window.used > 0 && window.resetsAt > now
    ? window.resetsAt
    : undefined;
}

export function profileRooms(
  { profiles, limits, best, working }: Profiles,
  now: Date,
): ProfileRoom[] {
  return profiles.flatMap((profile) => {
    const known = limits[profile];
    if (!known) return [];
    const { fiveHour, sevenDay } = known;
    return [
      {
        profile,
        best: profile === best,
        fiveHour: left(fiveHour),
        week: left(sevenDay),
        fiveHourReset: nextReset(fiveHour, now),
        weekReset: nextReset(sevenDay, now),
        working: working[profile] ?? 0,
      },
    ];
  });
}
