const plain = {
  escape: "\x1b",
  tab: "\t",
  backTab: "\x1b[Z",
  interrupt: "\x03",
  background: "\x02",
  enter: "\r",
  "1": "1",
  "2": "2",
  "3": "3",
  "4": "4",
} as const;

const arrows = { up: "A", down: "B", right: "C", left: "D" } as const;

export type TerminalKey = keyof typeof plain | keyof typeof arrows;

// Full-screen programs switch the arrows to another form (DECCKM).
export function keySequence(
  key: TerminalKey,
  { ctrl, applicationCursor }: { ctrl: boolean; applicationCursor: boolean },
): string {
  if (!(key in arrows)) return plain[key as keyof typeof plain];
  const letter = arrows[key as keyof typeof arrows];
  if (ctrl) return `\x1b[1;5${letter}`;
  return applicationCursor ? `\x1bO${letter}` : `\x1b[${letter}`;
}

// Focus and mouse reports and answers to queries come out of xterm.js the same way as typed text.
export const isReport = (data: string) =>
  data.startsWith("\x1b") &&
  /^(\[([IOM<]|[\d;?>=$]*[cnRtuy]$)|[P\]])/.test(data.slice(1));

export function withCtrl(typed: string): string {
  if (typed === " ") return "\x00";
  const arrow =
    typed.startsWith("\x1b") && /^[[O]([ABCD])$/.exec(typed.slice(1));
  if (arrow) return `\x1b[1;5${arrow[1]}`;
  return /^[a-z[\\\]^_]$/i.test(typed)
    ? String.fromCharCode(typed.toUpperCase().charCodeAt(0) & 0x1f)
    : typed;
}
