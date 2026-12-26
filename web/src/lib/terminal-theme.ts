import type { ITheme } from "@xterm/xterm";

export function terminalTheme(style: CSSStyleDeclaration): ITheme {
  const token = (name: string) => style.getPropertyValue(name).trim();
  return {
    background: token("--terminal"),
    foreground: token("--terminal-foreground"),
    cursor: token("--terminal-accent"),
    cursorAccent: token("--terminal"),
    selectionBackground: `${token("--terminal-accent")}55`,
  };
}
