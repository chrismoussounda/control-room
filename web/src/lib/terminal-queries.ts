import type { IDisposable, Terminal } from "@xterm/xterm";

const csiQueries = [
  { final: "c" },
  { prefix: ">", final: "c" },
  { prefix: "=", final: "c" },
  { final: "n" },
  { prefix: "?", final: "n" },
  { intermediates: "$", final: "p" },
  { prefix: "?", intermediates: "$", final: "p" },
  { prefix: ">", final: "q" },
  { prefix: "?", final: "u" },
  { final: "t" },
];
const dcsQueries = [
  { intermediates: "$", final: "q" },
  { intermediates: "+", final: "q" },
];
const colourQueries = [4, 10, 11, 12];

// xterm.js answers the questions programs ask the terminal (device attributes, cursor position,
// colours) by sending the answer as input. While muted, the questions are dropped before it sees them.
export function muteQueries(
  terminal: Terminal,
  muted: () => boolean,
): IDisposable {
  const handlers = [
    ...csiQueries.map((id) => terminal.parser.registerCsiHandler(id, muted)),
    ...dcsQueries.map((id) => terminal.parser.registerDcsHandler(id, muted)),
    ...colourQueries.map((code) =>
      terminal.parser.registerOscHandler(
        code,
        (data) => muted() && data.includes("?"),
      ),
    ),
  ];
  return { dispose: () => handlers.forEach((handler) => handler.dispose()) };
}
