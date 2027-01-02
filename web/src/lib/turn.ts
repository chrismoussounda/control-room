import type { Conversation, ConversationEntry } from "./conversation";
import type { Message, Question, Turn } from "./message-schema";
import type { Session } from "./session-schema";

export type Work = {
  since: Date;
  tokens: number;
  shell: boolean;
  call?: Message;
};

const midTurn = ["tool", "result", "thinking"];

export function turnUnderWay({
  turn,
  messages,
}: Pick<Conversation, "turn" | "messages">): Turn | undefined {
  let current = turn;
  let counted = new Set([turn?.response]);
  for (const message of messages) {
    if (message.kind === "turnEnd" || message.kind === "interrupted") {
      current = undefined;
      continue;
    }
    if (!current || message.opensTurn) {
      current = { startedAt: message.at, tokens: 0, response: "" };
      counted = new Set();
    }
    if (message.response && !counted.has(message.response)) {
      counted.add(message.response);
      current = { ...current, tokens: current.tokens + message.tokens };
    }
  }
  return current;
}

export function workUnderWay(
  session: Session | undefined,
  conversation: Conversation | undefined,
  entries: ConversationEntry[],
): Work | undefined {
  if (session?.status === "shell")
    return { since: session.statusSince, tokens: 0, shell: true };
  if (session?.status !== "busy") return undefined;
  const turn = conversation && turnUnderWay(conversation);
  const call = turn && pendingCall(entries, turn.startedAt);
  const last = conversation?.messages.at(-1);
  // Claude Code tells its status before it writes what it was asked: until then the turn held here is
  // the one before. A wait for the user also changes the status, but in the
  // middle of a turn, on a call or its result.
  const stale =
    !call &&
    last !== undefined &&
    last.at < session.statusSince &&
    !last.opensTurn &&
    !midTurn.includes(last.kind);
  if (!turn || stale)
    return { since: session.statusSince, tokens: 0, shell: false };
  return { since: turn.startedAt, tokens: turn.tokens, shell: false, call };
}

export function turnWork(
  conversation: Conversation | undefined,
  entries: ConversationEntry[],
  otherwise: Date,
): Work {
  const turn = conversation && turnUnderWay(conversation);
  if (!turn) return { since: otherwise, tokens: 0, shell: false };
  return {
    since: turn.startedAt,
    tokens: turn.tokens,
    shell: false,
    call: pendingCall(entries, turn.startedAt),
  };
}

// Only a question lists its choices in the conversation; those of a permission show in the terminal alone.
export function answerableQuestion(
  session: Session | undefined,
  conversation: Conversation | undefined,
  entries: ConversationEntry[],
  readDuring: number | undefined,
): Question | undefined {
  if (session?.status !== "waiting" || session.waitingFor !== "input needed")
    return undefined;
  // A conversation read before this wait can still show the question before.
  if (readDuring !== session.statusSince.getTime()) return undefined;
  const turn = conversation && turnUnderWay(conversation);
  const call = turn && pendingCall(entries, turn.startedAt);
  // Several questions of one call are one wait: a choice could answer another than the one meant.
  return call?.questions.length === 1 ? call.questions[0] : undefined;
}

// Claude Code often writes a question to its transcript only once it is answered.
export function requestIsUnseen(
  conversation: Conversation | undefined,
  entries: ConversationEntry[],
): boolean {
  if (!conversation) return false;
  const turn = turnUnderWay(conversation);
  return !turn || !pendingCall(entries, turn.startedAt);
}

function pendingCall(
  entries: ConversationEntry[],
  since: Date,
): Message | undefined {
  return entries.findLast(
    ({ message, result }) =>
      message.kind === "tool" && !result && message.at >= since,
  )?.message;
}
