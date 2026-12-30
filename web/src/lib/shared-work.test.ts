import { expect, it } from "vitest";
import type { Session } from "./session-schema";
import { sharedWork } from "./shared-work";

const shop = { root: "/work/shop", branch: "main", repository: "acme/shop" };

function placed(
  id: string,
  status: string,
  checkout: Session["checkout"],
  machine = "m1",
) {
  const session: Session = {
    id,
    status,
    checkout,
    profile: "claude",
    pid: 1,
    name: id,
    cwd: "/",
    startedAt: new Date(0),
    statusSince: new Date(0),
    contextTokens: 0,
  };
  return { machine, session };
}

const found = (...sessions: ReturnType<typeof placed>[]) =>
  sharedWork(sessions[0], sessions).map(({ kind, others, clash }) => [
    kind,
    others.map(({ session }) => session.id).join(),
    clash,
  ]);

it("tells sessions in one folder, and whether both are at work", () => {
  expect(
    found(placed("a", "busy", shop), placed("b", "waiting", shop)),
  ).toEqual([["folder", "b", true]]);
  expect(found(placed("a", "idle", shop), placed("b", "busy", shop))).toEqual([
    ["folder", "b", false],
  ]);
});

it("tells sessions in one folder outside of a repository", () => {
  expect(
    found(placed("a", "busy", undefined), placed("b", "busy", undefined)),
  ).toEqual([["folder", "b", true]]);
  expect(
    found(placed("a", "busy", undefined), placed("b", "busy", undefined, "m2")),
  ).toEqual([]);
});

it("tells sessions on one branch in two copies, on another machine too", () => {
  const copy = { ...shop, root: "/work/copy" };
  expect(
    found(
      placed("a", "busy", shop),
      placed("b", "busy", copy),
      placed("c", "idle", shop, "m2"),
    ),
  ).toEqual([["branch", "b,c", true]]);
});

it("says nothing when no work is shared", () => {
  const own = placed("a", "busy", shop);
  expect(found(own, placed("a", "busy", shop))).toEqual([]);
  expect(found(own, placed("b", "busy", undefined))).toEqual([]);
  expect(
    found(own, placed("b", "busy", { ...shop, root: "/t", branch: "x" })),
  ).toEqual([]);
  expect(found(placed("a", "idle", shop), placed("b", "idle", shop))).toEqual(
    [],
  );
  expect(
    found(
      placed("a", "busy", { root: "/one" }),
      placed("b", "busy", { root: "/two" }),
    ),
  ).toEqual([]);
});
