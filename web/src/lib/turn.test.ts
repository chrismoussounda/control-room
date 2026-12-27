import { expect, it } from "vitest";
import { conversationEntries } from "./conversation";
import { messagePageSchema } from "./message-schema";
import { sessionSchema } from "./session-schema";
import { requestIsUnseen, turnUnderWay, workUnderWay } from "./turn";

const time = (second: number) =>
  new Date(Date.UTC(2026, 11, 26, 10, 0, second));

function held(messages: object[], turn?: object) {
  return messagePageSchema.parse({
    transcript: "t",
    from: 0,
    to: 9,
    reset: false,
    turn,
    messages: messages.map((message, index) => ({
      id: String(index),
      at: time(index),
      ...message,
    })),
  });
}

function session(status: string, statusSince: Date) {
  return sessionSchema.parse({
    profile: "p",
    pid: 1,
    id: "a",
    name: "",
    cwd: "",
    status,
    startedAt: time(0),
    statusSince,
    contextTokens: 0,
  });
}

const opens = { kind: "user", opensTurn: true };
const says = (response: string, tokens: number) => ({
  kind: "assistant",
  response,
  tokens,
});

it("counts each response of the last turn once", () => {
  const turn = turnUnderWay(
    held([
      opens,
      says("r0", 100),
      { kind: "turnEnd" },
      opens,
      says("r1", 10),
      { kind: "user", text: "typed meanwhile" },
      says("r1", 10),
      says("r2", 5),
    ]),
  );

  expect(turn).toMatchObject({ startedAt: time(3), tokens: 15 });
});

it("goes on with the turn that the page cuts", () => {
  const before = { startedAt: time(-60), tokens: 40, response: "r1" };

  expect(
    turnUnderWay(held([says("r1", 10), says("r2", 5)], before)),
  ).toMatchObject({ startedAt: time(-60), tokens: 45 });
  expect(turnUnderWay(held([{ kind: "interrupted" }], before))).toBeUndefined();
});

it("does not take the turn before for the one that has just started", () => {
  const conversation = held([opens, says("r1", 10)]);
  const entries = conversationEntries(conversation.messages);

  expect(
    workUnderWay(session("busy", time(30)), conversation, entries),
  ).toMatchObject({ since: time(30), tokens: 0 });
  expect(
    workUnderWay(session("idle", time(30)), conversation, entries),
  ).toBeUndefined();
});

it.each(["user", "output", "compaction"])(
  "does not go back to the turn before after a %s line that starts no work",
  (kind) => {
    const conversation = held([opens, says("r1", 10), { kind }]);

    expect(
      workUnderWay(
        session("busy", time(30)),
        conversation,
        conversationEntries(conversation.messages),
      ),
    ).toMatchObject({ since: time(30), tokens: 0 });
  },
);

it("stays in the turn when a call was allowed after a wait", () => {
  const conversation = held([
    opens,
    { ...says("r1", 10), kind: "tool", toolId: "1", tool: "Bash" },
  ]);
  const work = workUnderWay(
    session("busy", time(30)),
    conversation,
    conversationEntries(conversation.messages),
  );

  expect(work).toMatchObject({ since: time(0), tokens: 10 });
  expect(work?.call?.tool).toBe("Bash");
});

it("stays in the turn when a question was just answered", () => {
  const conversation = held([
    opens,
    { ...says("r1", 10), kind: "tool", toolId: "1", tool: "AskUserQuestion" },
    { kind: "result", toolId: "1", text: "Red" },
  ]);
  const work = workUnderWay(
    session("busy", time(30)),
    conversation,
    conversationEntries(conversation.messages),
  );

  expect(work).toMatchObject({ since: time(0), tokens: 10, call: undefined });
});

it("sees the call that waits for a permission beside one that is done", () => {
  const call = (toolId: string) => ({
    ...says("r1", 10),
    kind: "tool",
    toolId,
    tool: "Bash",
  });
  const unseen = (messages: object[]) => {
    const conversation = held(messages);
    return requestIsUnseen(
      conversation,
      conversationEntries(conversation.messages),
    );
  };
  const done = { kind: "result", toolId: "2" };

  expect(unseen([opens, call("1"), call("2"), done])).toBe(false);
  expect(unseen([opens, call("2"), done])).toBe(true);
  expect(requestIsUnseen(undefined, [])).toBe(false);
});
