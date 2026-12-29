import { expect, it } from "vitest";
import { profileRooms } from "./profile-room";
import { profilesResponseSchema } from "./terminal-schema";

const now = new Date("2026-12-27T12:00:00Z");
const later = "2026-12-27T14:00:00Z";

it("tells what is left to each profile whose limits are known", () => {
  const answer = profilesResponseSchema.parse({
    profiles: ["claude", "claude-profile2", "claude-profile3"],
    limits: {
      claude: {
        fiveHour: { used: 22.6, resetsAt: later },
        sevenDay: { used: 101, resetsAt: later },
      },
      "claude-profile3": { fiveHour: { used: 0, resetsAt: later } },
    },
    best: "claude-profile3",
    working: { claude: 2 },
  });

  expect(profileRooms(answer, now)).toEqual([
    {
      profile: "claude",
      best: false,
      fiveHour: 77,
      week: 0,
      fiveHourReset: new Date(later),
      weekReset: new Date(later),
      working: 2,
    },
    {
      profile: "claude-profile3",
      best: true,
      fiveHour: 100,
      week: undefined,
      fiveHourReset: undefined,
      weekReset: undefined,
      working: 0,
    },
  ]);
});

it("reads the answer of an agent that knows no limits", () => {
  const answer = profilesResponseSchema.parse({ profiles: ["claude"] });

  expect(profileRooms(answer, now)).toEqual([]);
});
