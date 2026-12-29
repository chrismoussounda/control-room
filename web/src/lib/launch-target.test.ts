import { expect, it } from "vitest";
import { requestFor, targetKey, targetOf } from "./launch-target";

it("tells apart the same profile on two machines", () => {
  const here = { machine: "m1", target: "claude" };
  const there = { machine: "a/b", target: "claude" };

  expect(targetKey(here)).not.toBe(targetKey(there));
  expect(targetOf(targetKey(here))).toEqual(here);
  expect(targetOf(targetKey(there))).toEqual(there);
});

it("asks for a shell or for a profile, in a trimmed folder", () => {
  expect(requestFor("shell", " /work ")).toEqual({
    kind: "shell",
    cwd: "/work",
  });
  expect(requestFor("claude", "")).toEqual({
    kind: "claude",
    profile: "claude",
    cwd: "",
  });
});
