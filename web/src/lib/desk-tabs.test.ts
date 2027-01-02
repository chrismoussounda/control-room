import { expect, test } from "vitest";
import {
  isDeskPath,
  linkTo,
  placeOf,
  startTab,
  tabId,
  tabOfPath,
} from "./desk-tabs";

test("an address and its tab name the same place", () => {
  const id = tabOfPath("/machines/m1/sessions/s1/");
  expect(id).toBe(tabId("sessions", "m1", "s1"));
  expect(placeOf(id!)).toEqual({ kind: "sessions", machineId: "m1", id: "s1" });
  expect(linkTo(id)).toEqual({
    to: "/machines/$machineId/sessions/$id",
    params: { machineId: "m1", id: "s1" },
  });
});

test("keeps a name that holds a slash", () => {
  const id = tabOfPath("/machines/m1/browser/shop%2Fcart");
  expect(placeOf(id!)).toMatchObject({ id: "shop/cart" });
});

test("only what a pane can show is on the desk", () => {
  expect(isDeskPath("/")).toBe(true);
  expect(isDeskPath("/machines/m1/terminals/t1")).toBe(true);
  for (const path of [
    "/projects",
    "/machines",
    "/machines/m1/projects/shop",
    "/machines/m1/sessions",
  ])
    expect(isDeskPath(path)).toBe(false);
});

test("a start tab lives at the home address, as does a tab nobody knows", () => {
  expect(linkTo(startTab(1).id)).toEqual({ to: "/" });
  expect(linkTo("other/m1/x")).toEqual({ to: "/" });
  expect(linkTo(undefined)).toEqual({ to: "/" });
});
