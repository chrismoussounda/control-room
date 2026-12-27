import { expect, it } from "vitest";
import { conversationEntries, withNewer, withOlder } from "./conversation";
import { messagePageSchema } from "./message-schema";

function page(from: number, to: number, texts: string[], more = {}) {
  return messagePageSchema.parse({
    transcript: "t",
    from,
    to,
    reset: false,
    messages: texts.map((text, index) => ({
      id: `${from}-${index}`,
      kind: "user",
      at: "2026-12-26T10:00:00Z",
      text,
    })),
    ...more,
  });
}

const texts = (held: { messages: { text: string }[] }) =>
  held.messages.map((message) => message.text);

it("grows at both ends", () => {
  let held = withNewer(undefined, page(10, 20, ["b"]));
  held = withNewer(held, page(20, 30, ["c"]));
  held = withOlder(held, page(0, 10, ["a"]));

  expect(texts(held)).toEqual(["a", "b", "c"]);
  expect([held.from, held.to]).toEqual([0, 30]);
});

it("drops a page that no longer meets what is held", () => {
  const held = withNewer(undefined, page(10, 20, ["b"]));

  expect(withNewer(held, page(15, 30, ["b", "c"]))).toBe(held);
  expect(withOlder(held, page(0, 5, ["a"]))).toBe(held);
  expect(withNewer(held, page(20, 20, []))).toBe(held);
  expect(withNewer(held, page(20, 30, ["x"], { transcript: "u" }))).toBe(held);
});

it("starts again when the position is gone", () => {
  const held = withNewer(undefined, page(10, 20, ["b"]));
  const reset = page(0, 5, ["z"], { transcript: "u", reset: true });

  expect(texts(withNewer(held, reset))).toEqual(["z"]);
  expect(texts(withOlder(held, reset))).toEqual(["z"]);
});

it("puts a result with its call", () => {
  const { messages } = page(0, 10, ["call", "done", "orphan"]);
  Object.assign(messages[0], { kind: "tool", toolId: "1" });
  Object.assign(messages[1], { kind: "result", toolId: "1" });
  Object.assign(messages[2], { kind: "result", toolId: "0" });

  const entries = conversationEntries(messages);

  expect(entries).toHaveLength(1);
  expect(entries[0].result?.text).toBe("done");
});

it("knows the turn that its oldest page cuts", () => {
  const turn = { startedAt: "2026-12-26T09:00:00Z", tokens: 5 };
  const held = withNewer(undefined, page(10, 20, ["b"], { turn }));

  expect(withNewer(held, page(20, 30, ["c"])).turn?.tokens).toBe(5);
  expect(withOlder(held, page(0, 10, ["a"])).turn).toBeUndefined();
});
