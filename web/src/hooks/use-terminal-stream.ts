import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { useEffect, useRef, useState } from "react";
import type { TerminalLine } from "@/lib/channel";
import { muteQueries } from "@/lib/terminal-queries";
import { terminalTheme } from "@/lib/terminal-theme";
import { useChannelStore } from "@/stores/channel";

export type StreamState =
  "connecting" | "open" | "reconnecting" | "exited" | "gone";

export function useTerminalStream(machine: string, id: string) {
  const channel = useChannelStore((state) => state.channel);
  const containerRef = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<StreamState>("connecting");
  const [exitCode, setExitCode] = useState<number>();

  useEffect(() => {
    const container = containerRef.current;
    if (!container || !channel) return;

    const terminal = new Terminal({
      cursorBlink: true,
      fontFamily: "'Cascadia Mono', Consolas, ui-monospace, monospace",
      theme: terminalTheme(getComputedStyle(document.documentElement)),
      fontSize: 14,
      scrollback: 5_000,
    });
    const fit = new FitAddon();
    terminal.loadAddon(fit);
    terminal.open(container);
    fit.fit();

    const encoder = new TextEncoder();
    let line: TerminalLine | undefined;
    let opening = 0;
    // xterm.js answers the terminal queries found in a replay; sent on, the answers would be typed into the program.
    let replaying = false;
    let answering = false;
    const muted = muteQueries(terminal, () => replaying || !answering);

    // A browser slows a hidden page down too much to answer a program in time: the page in use takes the role.
    const claim = () => {
      if (!replaying && !answering) line?.control({ type: "claim" });
    };

    const closeLine = channel.openTerminal(machine, id, {
      opened(opened) {
        line = opened;
        opening += 1;
        replaying = true;
        answering = false;
        // The agent replays its recent output each time the terminal is opened.
        terminal.reset();
        setState("open");
        // A replay can have lost the start of what a full-screen program drew: a real change of size makes it draw again.
        opened.control({
          type: "resize",
          cols: terminal.cols,
          rows: Math.max(terminal.rows - 1, 1),
        });
        opened.control({
          type: "resize",
          cols: terminal.cols,
          rows: terminal.rows,
        });
      },
      data: (bytes) => terminal.write(bytes),
      control(message) {
        if (message.type === "replay") {
          replaying = !message.answer;
          answering = message.answer;
        } else if (message.type === "ready") {
          answering = message.answers;
          const current = opening;
          terminal.write("", () => {
            if (opening !== current) return;
            replaying = false;
            if (document.hasFocus()) claim();
          });
        } else if (message.type === "answers") {
          answering = message.value;
        } else {
          setExitCode(message.code);
          setState("exited");
        }
      },
      lost() {
        line = undefined;
        setState("reconnecting");
      },
      closed(reason) {
        line = undefined;
        if (reason === "gone") setState("gone");
      },
    }).close;

    window.addEventListener("focus", claim);
    const typed = terminal.onData((data) => {
      if (replaying) return;
      claim();
      line?.write(encoder.encode(data));
    });
    const resized = terminal.onResize(({ cols, rows }) =>
      line?.control({ type: "resize", cols, rows }),
    );
    const observer = new ResizeObserver(() => fit.fit());
    observer.observe(container);
    terminal.focus();

    return () => {
      observer.disconnect();
      window.removeEventListener("focus", claim);
      typed.dispose();
      muted.dispose();
      resized.dispose();
      closeLine();
      terminal.dispose();
    };
  }, [channel, machine, id]);

  return { containerRef, state, exitCode };
}
