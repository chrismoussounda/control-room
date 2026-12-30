import { expect, it } from "vitest";
import { messageSchema } from "./message-schema";
import { unwritten, type SentMessage } from "./sent-messages";

const user = (id: string, text: string, cut = false) =>
  messageSchema.parse({
    id,
    kind: "user",
    at: "2026-12-26T10:00:00Z",
    text,
    cut,
  });
const sent = (id: number, text: string, after?: string): SentMessage => ({
  id,
  text,
  after,
  sentAt: Date.parse("2026-12-26T10:00:00Z"),
  accepted: true,
});

it("drops a message once the conversation shows it", () => {
  expect(unwritten([sent(1, "go  on\n")], [user("a", "go on")])).toEqual([]);
});

it("keeps a message that only an earlier one repeats", () => {
  const again = sent(1, "go on", "a");
  expect(unwritten([again], [user("a", "go on")])).toEqual([again]);
});

it("takes one written message for one sent", () => {
  const [first, second] = [sent(1, "yes"), sent(2, "yes")];
  const written = [user("a", "yes")];
  const left = unwritten([first, second], written);
  expect(left).toEqual([{ ...second, after: "a" }]);
  expect(unwritten(left, written)).toEqual(left);
});

it("knows a long message by the start that is shown", () => {
  expect(
    unwritten([sent(1, "one two three")], [user("a", "one two…", true)]),
  ).toEqual([]);
});

it("does not take an old message for one sent before the conversation was read", () => {
  const early = {
    ...sent(1, "continue"),
    sentAt: Date.parse("2026-12-26T11:00:00Z"),
  };
  expect(unwritten([early], [user("a", "continue")])).toEqual([early]);
});
