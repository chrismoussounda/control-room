import { expect, it } from "vitest";
import { nearestSize, pageSize } from "./page-size";

it.each([
  [412, 780, true],
  [239, 780, false],
  [412, 2561, false],
  [412.5, 780, false],
  [Number.NaN, 780, false],
])("takes %d by %d: %s", (width, height, fits) => {
  expect(pageSize(width, height)).toEqual(fits ? { width, height } : undefined);
});

it("brings a screen that is too large or too small within the limits", () => {
  expect(nearestSize(3840, 200.4)).toEqual({ width: 2560, height: 240 });
});
