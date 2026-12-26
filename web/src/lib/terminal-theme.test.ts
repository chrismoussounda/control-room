import { expect, it } from "vitest";
import { terminalTheme } from "./terminal-theme";

it("takes the terminal colours from the page's tokens", () => {
  const root = document.createElement("div");
  root.style.setProperty("--terminal", " #14161a");
  root.style.setProperty("--terminal-foreground", "#e8e6e1");
  root.style.setProperty("--terminal-accent", "#f5a524");

  expect(terminalTheme(root.style)).toEqual({
    background: "#14161a",
    foreground: "#e8e6e1",
    cursor: "#f5a524",
    cursorAccent: "#14161a",
    selectionBackground: "#f5a52455",
  });
});
