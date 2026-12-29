import { expect, it, vi } from "vitest";
import { createActionQueue } from "./action-queue";
import type { BrowserAction } from "./browser-schema";

it("sends one action at a time and joins what is typed meanwhile", async () => {
  const sent: BrowserAction[] = [];
  let answer = () => {};
  const settled = vi.fn();
  const push = createActionQueue((action) => {
    sent.push({ ...action });
    return new Promise<void>((resolve) => (answer = resolve));
  }, settled);

  push({ do: "click", x: 0, y: 1 });
  push({ do: "text", value: "a" });
  push({ do: "text", value: "b" });
  push({ do: "key", value: "Enter" });
  expect(sent).toEqual([{ do: "click", x: 0, y: 1 }]);

  answer();
  await vi.waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[1]).toEqual({ do: "text", value: "ab" });
  answer();
  await vi.waitFor(() => expect(sent).toHaveLength(3));
  answer();
  await vi.waitFor(() => expect(settled).toHaveBeenCalledExactlyOnceWith());
});

it("cuts a long paste into pieces, in order", async () => {
  const sent: string[] = [];
  const push = createActionQueue(async (action) => {
    if (action.do === "text") sent.push(action.value);
  }, vi.fn());
  const paste = "x".repeat(1_500) + "y".repeat(700);

  push({ do: "text", value: paste });

  await vi.waitFor(() => expect(sent.join("")).toBe(paste));
  expect(sent.every((piece) => piece.length <= 1_000)).toBe(true);
});

it("does not part an emoji", async () => {
  const sent: string[] = [];
  const push = createActionQueue(async (action) => {
    if (action.do === "text") sent.push(action.value);
  }, vi.fn());

  push({ do: "text", value: "x".repeat(999) + "\u{1F600}y" });

  await vi.waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[1]).toBe("\u{1F600}y");
});

it("adds up the turns of a wheel, and gives control back at once", async () => {
  const sent: BrowserAction[] = [];
  let answer = () => {};
  const push = createActionQueue((action) => {
    sent.push(action);
    return new Promise<void>((resolve) => (answer = resolve));
  }, vi.fn());

  push({ do: "back" });
  push({ do: "wheel", x: 0, y: 0, value: 30 });
  push({ do: "wheel", x: 0.5, y: 0.5, value: 12 });
  answer();
  await vi.waitFor(() => expect(sent).toHaveLength(2));
  expect(sent[1]).toEqual({ do: "wheel", x: 0.5, y: 0.5, value: 42 });

  push({ do: "key", value: "Enter" });
  push({ do: "give" });
  expect(sent[2]).toEqual({ do: "give" });
  answer();
  await Promise.resolve();
  expect(sent).toHaveLength(3);
});

it("drops what follows a refused action, and goes on with the next one", async () => {
  const sent: string[] = [];
  const settled = vi.fn();
  const push = createActionQueue(async (action) => {
    sent.push(action.do);
    if (action.do === "click") throw new Error("refused");
  }, settled);

  push({ do: "click", x: 0, y: 0 });
  push({ do: "back" });
  await vi.waitFor(() => expect(settled).toHaveBeenCalledOnce());
  expect(settled.mock.calls[0][1]).toEqual([
    { do: "click", x: 0, y: 0 },
    { do: "back" },
  ]);
  push({ do: "take" });

  await vi.waitFor(() => expect(settled).toHaveBeenCalledTimes(2));
  expect(sent).toEqual(["click", "take"]);
});
