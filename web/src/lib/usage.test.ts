import { expect, it } from "vitest";
import { isPressing, mostPressing, sharesOf } from "./usage";
import { usageSchema } from "./usage-schema";

const resetsAt = "2027-01-02T10:00:00Z";
const told = {
  profile: "main",
  tokens: 90_000,
  window: 200_000,
  at: resetsAt,
  limits: { fiveHour: { used: 61.6, resetsAt } },
};

it("measures the context against the handoff, or the window without one", () => {
  const [context, fiveHour] = sharesOf(usageSchema.parse(told));
  expect(context).toEqual({ of: "context", percent: 45 });
  expect(fiveHour).toMatchObject({ of: "fiveHour", percent: 62 });
  const near = sharesOf(usageSchema.parse({ ...told, handoffAt: 100_000 }));
  expect(near[0]).toEqual({ of: "handoff", percent: 90 });
});

it("puts forward what runs out first", () => {
  const most = (more: object) =>
    mostPressing(sharesOf(usageSchema.parse({ ...told, ...more })));
  expect(most({})?.of).toBe("fiveHour");
  expect(most({ handoffAt: 100_000 })?.of).toBe("handoff");
  expect(most({ window: 0, limits: undefined })).toBeUndefined();
  expect(isPressing({ of: "week", percent: 80 })).toBe(true);
  expect(isPressing({ of: "week", percent: 79 })).toBe(false);
});
