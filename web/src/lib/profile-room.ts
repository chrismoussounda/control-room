import type { Profiles } from "./terminal-schema";

export type ProfileRoom = {
  profile: string;
  best: boolean;
  fiveHour?: number;
  week?: number;
  fiveHourReset?: Date;
};

type Window = NonNullable<Profiles["limits"][string]["fiveHour"]>;

function left(window: Window | undefined): number | undefined {
  return window && Math.max(0, Math.round(100 - window.used));
}

export function profileRooms(
  { profiles, limits, best }: Profiles,
  now: Date,
): ProfileRoom[] {
  return profiles.flatMap((profile) => {
    const known = limits[profile];
    if (!known) return [];
    const { fiveHour, sevenDay } = known;
    const spending =
      fiveHour && fiveHour.used > 0 && fiveHour.resetsAt > now
        ? fiveHour.resetsAt
        : undefined;
    return [
      {
        profile,
        best: profile === best,
        fiveHour: left(fiveHour),
        week: left(sevenDay),
        fiveHourReset: spending,
      },
    ];
  });
}
