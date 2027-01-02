import { expect, test } from "vitest";
import {
  afterChange,
  closeTab,
  type Desk,
  emptyDesk,
  openBeside,
  openStart,
  openTab,
  panesOf,
  replaceTab,
  type Room,
  shownTab,
  sideBySide,
} from "./desk-model";
import { type DeskTab, tabId } from "./desk-tabs";

const tab = (name: string): DeskTab => ({
  id: tabId("sessions", "m1", name),
  data: null,
});
const [a, b, c, d, e] = ["a", "b", "c", "d", "e"].map(tab);
const ids = (desk: Desk) =>
  panesOf(desk.model).map(({ tabs }) => tabs.map(({ id }) => id.slice(-1)));
const shown = (desk: Desk) => shownTab(desk)?.slice(-1);

test("opens a tab after the one shown, and shows one that is already open", () => {
  const two = openTab(openTab(emptyDesk, a), b);
  expect(ids(two)).toEqual([["a", "b"]]);
  expect(shown(two)).toBe("b");

  const back = openTab(two, a);
  expect(ids(back)).toEqual([["a", "b"]]);
  expect(shown(back)).toBe("a");
  expect(ids(openTab(back, c))).toEqual([["a", "c", "b"]]);
  expect(openTab(back, a)).toBe(back);
});

test("a start tab gives its place to what is opened from it", () => {
  const start = openStart(openTab(emptyDesk, a), "first");
  expect(ids(start)).toEqual([["a", "1"]]);
  expect(ids(openTab(start, b))).toEqual([["a", "b"]]);
});

test("opens beside, sharing the room of the pane in use", () => {
  const two = openBeside(openTab(emptyDesk, a), b);
  expect(ids(two)).toEqual([["a"], ["b"]]);
  expect(shown(two)).toBe("b");

  const three = openBeside(two, c);
  expect(ids(three)).toEqual([["a"], ["b"], ["c"]]);
  const { root } = three.model;
  expect(
    root.type === "split" && root.children.map(({ size }) => size),
  ).toEqual([50, 25, 25]);
  expect(new Set(panesOf(three.model).map(({ id }) => id)).size).toBe(3);
});

test("beside moves a tab of the same pane, and only shows one of another pane", () => {
  const two = openTab(openTab(emptyDesk, a), b);
  expect(ids(openBeside(two, b))).toEqual([["a"], ["b"]]);
  expect(ids(openBeside(two, a))).toEqual([["b"], ["a"]]);

  const split = openBeside(two, c);
  const seen = openBeside(split, a);
  expect(ids(seen)).toEqual([["a", "b"], ["c"]]);
  expect(shown(seen)).toBe("a");
});

test("beside opens in place where there is nothing to keep", () => {
  expect(ids(openBeside(emptyDesk, a))).toEqual([["a"]]);
  expect(ids(openBeside(openTab(emptyDesk, a), a))).toEqual([["a"]]);
  expect(ids(openBeside(openStart(emptyDesk, "first"), a))).toEqual([["a"]]);
});

test("splits a pane of a column, and leaves its neighbours alone", () => {
  const grid = sideBySide(emptyDesk, [a, b, c, d], { columns: 2, rows: 2 });
  const split = openBeside(grid, e);
  expect(ids(split)).toEqual([["a"], ["e"], ["c"], ["b"], ["d"]]);
});

test("lays sessions out by the room there is", () => {
  const all = [a, b, c, d, e];
  const columns = (count: number, room: Room) => {
    const { root } = sideBySide(emptyDesk, all.slice(0, count), room).model;
    return root.type === "split" && root.orientation === "horizontal"
      ? root.children.length
      : 1;
  };
  const wide = { columns: 4, rows: 2 };
  expect(columns(2, wide)).toBe(2);
  expect(columns(3, wide)).toBe(3);
  expect(columns(4, wide)).toBe(2);
  expect(columns(5, wide)).toBe(3);
  expect(columns(3, { columns: 2, rows: 2 })).toBe(2);
  expect(columns(4, { columns: 3, rows: 1 })).toBe(3);
  expect(columns(3, { columns: 1, rows: 3 })).toBe(1);
});

test("side by side closes nothing: the rest waits behind the panes", () => {
  const before = openStart(openTab(openTab(emptyDesk, d), a), "first");
  const after = sideBySide(before, [a, b], { columns: 2, rows: 2 });
  expect(ids(after)).toEqual([["a", "d"], ["b"]]);
  expect(shown(after)).toBe("a");

  const small = sideBySide(emptyDesk, [a, b, c, d], { columns: 2, rows: 1 });
  expect(ids(small)).toEqual([
    ["a", "c"],
    ["b", "d"],
  ]);
  const room = { columns: 2, rows: 2 };
  expect(sideBySide(before, [], room)).toBe(before);
});

test("opening in a pane that a maximised one hides brings the layout back", () => {
  const two = openBeside(openTab(emptyDesk, a), b);
  const large: Desk = {
    ...two,
    model: { ...two.model, maximizedTabsetId: two.active },
  };
  expect(openTab(large, a).model.maximizedTabsetId).toBeUndefined();
  expect(openTab(large, c).model.maximizedTabsetId).toBe(two.active);
});

test("the pane in use follows its tab, and falls back when it is closed", () => {
  const two = openBeside(openTab(emptyDesk, a), b);
  const moved = openTab(openTab(emptyDesk, a), b);
  expect(afterChange(two, moved.model).active).toBe("first");
  expect(afterChange(two, openTab(emptyDesk, a).model).active).toBe("first");
});

test("closing the pane in use falls back to its neighbour", () => {
  const three = openBeside(openBeside(openTab(emptyDesk, a), b), c);
  const closed = openBeside(openTab(emptyDesk, a), b);
  expect(afterChange(three, closed.model).active).toBe(closed.active);
});

test("a tab takes the place of another without moving the reader", () => {
  const start = openStart(openTab(emptyDesk, a), "first");
  const away = openBeside(openTab(start, a), c);
  const made = replaceTab(away, "start/1", b);
  expect(ids(made)).toEqual([["a", "b"], ["c"]]);
  expect(shown(made)).toBe("c");
  expect(shown(replaceTab(start, "start/1", b))).toBe("b");

  const since = replaceTab(openTab(emptyDesk, a), "start/1", b);
  expect(ids(since)).toEqual([["a", "b"]]);
  expect(shown(since)).toBe("a");
  expect(shown(replaceTab(emptyDesk, undefined, b))).toBe("b");
});

test("closes a tab, its pane with the last one, and nothing twice", () => {
  const two = openBeside(openTab(openTab(emptyDesk, a), b), c);
  const closed = closeTab(two, c.id);
  expect(ids(closed)).toEqual([["a", "b"]]);
  expect(shown(closed)).toBe("b");
  expect(shown(closeTab(closed, b.id))).toBe("a");
  expect(closeTab(closed, c.id)).toBe(closed);

  const last = closeTab(openTab(emptyDesk, a), a.id);
  expect(ids(last)).toEqual([[]]);
  expect(shown(last)).toBeUndefined();

  const large = {
    ...two,
    model: { ...two.model, maximizedTabsetId: two.active },
  };
  expect(closeTab(large, c.id).model.maximizedTabsetId).toBeUndefined();
});
