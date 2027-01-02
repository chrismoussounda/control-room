import { expect, test } from "vitest";
import { emptyDesk, openTab } from "@/lib/desk-model";
import { tabId } from "@/lib/desk-tabs";
import { readDesk } from "./desk";

test("reads back what it stored", () => {
  const tab = { id: tabId("sessions", "m1", "a"), data: null };
  const desk = openTab(emptyDesk, tab);
  const read = readDesk(JSON.parse(JSON.stringify(desk)));
  expect(read.active).toBe("first");
  expect(read.model.root).toMatchObject({ tabs: [{ id: tab.id }] });
});

test("starts empty from broken data, and drops a tab nobody can read", () => {
  for (const stored of [undefined, null, {}, { model: {}, active: "x" }])
    expect(readDesk(stored)).toEqual(emptyDesk);

  const root = { type: "tabset", id: "p", tabs: [{ id: "sessions/%/a" }] };
  const read = readDesk({ model: { version: 1, root }, active: 3 });
  expect(read.model.root).toMatchObject({ tabs: [] });
  expect(read.active).toBe("p");
});
