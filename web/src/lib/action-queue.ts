import type { BrowserAction } from "./browser-schema";

// The agent takes 4 KB in one request.
const longestText = 1_000;

function pieces(text: string): string[] {
  const cut = [];
  for (let from = 0; from < text.length;) {
    let to = from + longestText;
    // An emoji is two units, which must not be parted.
    if (/[\uD800-\uDBFF]/.test(text.charAt(to - 1))) to -= 1;
    cut.push(text.slice(from, to));
    from = to;
  }
  return cut;
}

// What two actions that follow each other come to as one, if they can.
function joined(
  last: BrowserAction | undefined,
  next: BrowserAction,
): BrowserAction | undefined {
  if (last?.do === "wheel" && next.do === "wheel")
    return { ...next, value: last.value + next.value };
  if (last?.do === "text" && next.do === "text") {
    const value = last.value + next.value;
    return value.length <= longestText ? { do: "text", value } : undefined;
  }
  return undefined;
}

// Actions leave one at a time, or fast typing arrives in the wrong order. Taking and giving control
// do not wait for the others, and drop them.
export function createActionQueue(
  send: (action: BrowserAction) => Promise<unknown>,
  onSettled: (error?: unknown, undone?: BrowserAction[]) => void,
) {
  let waiting: BrowserAction[] = [];
  let sending = false;

  async function drain() {
    sending = true;
    let current: BrowserAction | undefined;
    try {
      while ((current = waiting.shift())) await send(current);
      onSettled();
    } catch (error) {
      // What was meant to follow a refused action makes no sense without it.
      const undone = current ? [current, ...waiting] : waiting;
      waiting = [];
      onSettled(error, undone);
    }
    sending = false;
  }

  return (action: BrowserAction) => {
    if (action.do === "take" || action.do === "give") {
      waiting = [];
      send(action).then(
        () => onSettled(),
        (error: unknown) => onSettled(error, [action]),
      );
      return;
    }
    const both = joined(waiting.at(-1), action);
    if (both) waiting[waiting.length - 1] = both;
    else if (action.do === "text")
      waiting.push(
        ...pieces(action.value).map(
          (value) => ({ do: "text", value }) as const,
        ),
      );
    else waiting.push(action);
    if (!sending) void drain();
  };
}
