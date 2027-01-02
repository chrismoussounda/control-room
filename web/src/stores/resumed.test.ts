import { afterEach, expect, it } from "vitest";
import type { Session } from "@/lib/session-schema";
import { resetChannelStore, useChannelStore } from "./channel";
import { useResumedStore } from "./resumed";

const listed = { m1: [{ id: "a" } as Session] };

afterEach(() => {
  resetChannelStore();
  useResumedStore.setState({ terminals: {} });
});

it("waits for a resumed session until it is listed", () => {
  useResumedStore.getState().start("m1", "a", "t9");
  useResumedStore.getState().start("m1", "b", "t8");
  useChannelStore.setState({ sessions: listed });
  expect(useResumedStore.getState().terminals).toEqual({ "m1/b": "t8" });
});

it("does not wait for a session that is already listed", () => {
  useChannelStore.setState({ sessions: listed });
  useResumedStore.getState().start("m1", "a", "t9");
  expect(useResumedStore.getState().terminals).toEqual({});
});
