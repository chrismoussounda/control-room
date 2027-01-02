import { expect, test } from "vitest";
import { subagentAddress, subagentPlace } from "./subagent-place";

test("an address names a session and its subagent", () => {
  const place = { session: "ed07-c8", subagent: "a1.b" };
  expect(subagentPlace(subagentAddress(place))).toEqual(place);
  expect(subagentPlace("ed07-c8")).toEqual({
    session: "ed07-c8",
    subagent: "",
  });
});
