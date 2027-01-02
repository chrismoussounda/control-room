import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import "@xterm/xterm/css/xterm.css";
import { useCallback, useEffect, useRef, useState } from "react";
import type { TerminalLine } from "@/lib/channel";
import { onTouchScreen } from "@/lib/layout";
import { watchComposition } from "@/lib/terminal-composition";
import {
  isReport,
  keySequence,
  type TerminalKey,
  withCtrl,
} from "@/lib/terminal-keys";
import { muteQueries } from "@/lib/terminal-queries";
import { terminalTheme } from "@/lib/terminal-theme";
import { blurWithKeyboard } from "@/lib/touch-keyboard";
import { watchTouchScroll } from "@/lib/touch-scroll";
import { useChannelStore } from "@/stores/channel";
import { usePane } from "./use-pane";

// What Claude Code scrolls for one report of the wheel; it speeds up when they come faster.
const rowsPerReport = 3;

export type StreamState =
  "connecting" | "open" | "reconnecting" | "exited" | "gone";

export function useTerminalStream(machine: string, id: string) {
  const channel = useChannelStore((state) => state.channel);
  const pane = usePane();
  const isActive = pane?.isActive;
  const active = pane?.active ?? false;
  const containerRef = useRef<HTMLDivElement>(null);
  const [state, setState] = useState<StreamState>("connecting");
  const [exitCode, setExitCode] = useState<number>();
  const terminalRef = useRef<Terminal>(undefined);
  const compositionRef = useRef<ReturnType<typeof watchComposition>>(undefined);
  const ctrlRef = useRef(false);
  const [ctrl, setCtrl] = useState(false);
  const [replayed, setReplayed] = useState(false);

  const holdCtrl = useCallback((held: boolean) => {
    ctrlRef.current = held;
    setCtrl(held);
  }, []);

  const press = useCallback(
    (key: TerminalKey) => {
      const terminal = terminalRef.current;
      if (!terminal) return;
      const ctrl = ctrlRef.current;
      holdCtrl(false);
      compositionRef.current?.finish();
      const sequence = keySequence(key, {
        ctrl,
        applicationCursor: terminal.modes.applicationCursorKeysMode,
      });
      terminal.input(sequence);
    },
    [holdCtrl],
  );

  useEffect(() => {
    const container = containerRef.current;
    if (!container || !channel) return;

    const terminal = new Terminal({
      cursorBlink: true,
      fontFamily:
        "'Cascadia Mono', Consolas, 'Terminal Symbols', ui-monospace, monospace",
      theme: terminalTheme(getComputedStyle(document.documentElement)),
      fontSize: 14,
      scrollback: 5_000,
    });
    const fit = new FitAddon();
    terminal.loadAddon(fit);
    terminal.open(container);
    terminalRef.current = terminal;
    const composition = watchComposition(terminal.textarea!, (letters) => {
      if (!ctrlRef.current || letters.length > 1) return false;
      terminal.input(letters);
      return true;
    });
    compositionRef.current = composition;
    fit.fit();

    const touch = watchTouchScroll(
      container,
      () =>
        (terminal.element!.clientHeight / terminal.rows) *
        (terminal.modes.mouseTrackingMode === "none" ? 1 : rowsPerReport),
      (rows, at) => {
        const scrollsItself =
          terminal.modes.mouseTrackingMode !== "none" ||
          terminal.buffer.active.type === "alternate";
        if (!scrollsItself) return terminal.scrollLines(rows);
        // xterm.js hands a wheel on to the program, in the form that it asked for.
        for (let row = 0; row < Math.abs(rows); row += 1)
          terminal.element!.dispatchEvent(
            new WheelEvent("wheel", {
              deltaY: Math.sign(rows),
              deltaMode: WheelEvent.DOM_DELTA_LINE,
              clientX: at.x,
              clientY: at.y,
              bubbles: true,
              cancelable: true,
            }),
          );
      },
    );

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
        setReplayed(false);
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
          setReplayed(message.answer);
          answering = message.answer;
        } else if (message.type === "ready") {
          answering = message.answers;
          const current = opening;
          terminal.write("", () => {
            if (opening !== current) return;
            replaying = false;
            setReplayed(true);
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
      if (replaying || composition.isEnding()) return;
      claim();
      const held = ctrlRef.current && !isReport(data);
      line?.write(encoder.encode(held ? withCtrl(data) : data));
      if (held) holdCtrl(false);
    });
    const resized = terminal.onResize(({ cols, rows }) =>
      line?.control({ type: "resize", cols, rows }),
    );
    const observer = new ResizeObserver(() => fit.fit());
    observer.observe(container);
    // On a touch screen the keyboard would hide what one came to read: a tap in the terminal opens it.
    const keyboard = onTouchScreen()
      ? blurWithKeyboard(terminal.textarea!)
      : undefined;
    if (!keyboard && (isActive?.() ?? true)) terminal.focus();

    return () => {
      observer.disconnect();
      window.removeEventListener("focus", claim);
      keyboard?.dispose();
      touch.dispose();
      typed.dispose();
      muted.dispose();
      resized.dispose();
      closeLine();
      composition.dispose();
      compositionRef.current = undefined;
      terminalRef.current = undefined;
      terminal.dispose();
    };
  }, [channel, machine, id, isActive, holdCtrl]);

  // Its pane can come into use without a press in it: from the list, or when another one closes.
  useEffect(() => {
    const own = containerRef.current?.closest("[data-tabset]");
    if (!active || onTouchScreen() || own?.contains(document.activeElement))
      return;
    terminalRef.current?.focus();
  }, [active]);

  return {
    containerRef,
    state,
    exitCode,
    takesKeys: state === "open" && replayed,
    press,
    ctrl,
    toggleCtrl() {
      compositionRef.current?.finish();
      holdCtrl(!ctrlRef.current);
    },
  };
}
