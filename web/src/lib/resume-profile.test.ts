import { expect, it } from "vitest";
import { resumeProfile } from "./resume-profile";

const past = { id: "a", title: "Pay", at: new Date(), tokens: 0 };
const known = {
  profiles: ["one", "two", "three"],
  limits: {},
  working: {},
  signedOut: ["one"],
};

it("resumes on the profile with the most room that holds the conversation", () => {
  const held = { ...past, profiles: ["one", "two"] };
  expect(resumeProfile(held, { ...known, best: "two" })).toBe("two");
  expect(resumeProfile(held, { ...known, best: "three" })).toBe("two");
  expect(resumeProfile({ ...past, profiles: ["one"] }, known)).toBe("one");
  expect(resumeProfile(held, undefined)).toBeUndefined();
});
