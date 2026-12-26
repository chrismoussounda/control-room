import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { useEffect, useRef, useState } from "react";
import { terminalsApi } from "@/lib/api";
import { muteQueries } from "@/lib/terminal-queries";
import { terminalTheme } from "@/lib/terminal-theme";
import {
  claimFrame,
  controlMessageOf,
  inputFrames,
  reconnectDelay,
  resizeFrame,
} from "@/lib/terminal-stream";

export type StreamState = "connecting" | "open" | "reconnecting" | "exited";

export function useTerminalStream(id: string) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<StreamState>("connecting");
  const [exitCode, setExitCode] = useState<number>();

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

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
    let socket: WebSocket | undefined;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let attempt = 0;
    let finished = false;
    // xterm.js answers the terminal queries found in a replay; sent on, the answers would be typed into the program.
    let replaying = false;
    let answering = false;
    const muted = muteQueries(terminal, () => replaying || !answering);

    const send = (frame: string | Uint8Array<ArrayBuffer>) => {
      if (socket?.readyState === WebSocket.OPEN) socket.send(frame);
    };

    const connect = () => {
      const opened = terminalsApi.openStream(id);
      socket = opened;
      socket.onopen = () => {
        attempt = 0;
        replaying = true;
        answering = false;
        // The agent replays its recent output on every connection.
        terminal.reset();
        setState("open");
        // A replay can have lost the start of what a full-screen program drew: a real change of size makes it draw again.
        send(resizeFrame(terminal.cols, Math.max(terminal.rows - 1, 1)));
        send(resizeFrame(terminal.cols, terminal.rows));
      };
      socket.onmessage = (event: MessageEvent<string | ArrayBuffer>) => {
        if (typeof event.data !== "string") {
          terminal.write(new Uint8Array(event.data));
          return;
        }
        const message = controlMessageOf(event.data);
        if (message?.type === "replay") {
          replaying = !message.answer;
          answering = message.answer;
        } else if (message?.type === "ready") {
          answering = message.answers;
          terminal.write("", () => {
            if (socket !== opened) return;
            replaying = false;
            if (document.hasFocus()) claim();
          });
        } else if (message?.type === "answers") {
          answering = message.value;
        } else if (message?.type === "exit") {
          finished = true;
          setExitCode(message.code);
          setState("exited");
        }
      };
      socket.onclose = () => {
        if (finished) return;
        setState("reconnecting");
        retry = setTimeout(connect, reconnectDelay(attempt));
        attempt += 1;
      };
    };

    // A browser slows a hidden page down too much to answer a program in time: the page in use takes the role.
    const claim = () => {
      if (!replaying && !answering) send(claimFrame);
    };
    window.addEventListener("focus", claim);
    const typed = terminal.onData((data) => {
      if (replaying) return;
      claim();
      for (const frame of inputFrames(encoder.encode(data))) send(frame);
    });
    const resized = terminal.onResize(({ cols, rows }) =>
      send(resizeFrame(cols, rows)),
    );
    const observer = new ResizeObserver(() => fit.fit());
    observer.observe(container);
    connect();
    terminal.focus();

    return () => {
      finished = true;
      clearTimeout(retry);
      observer.disconnect();
      window.removeEventListener("focus", claim);
      typed.dispose();
      muted.dispose();
      resized.dispose();
      socket?.close();
      terminal.dispose();
    };
  }, [id]);

  return { containerRef, state, exitCode };
}
