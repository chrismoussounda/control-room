import {
  type HubFrame,
  hubFrameSchema,
  type PageControl,
} from "./channel-schema";
import type { Machine } from "./machine-schema";
import type { Session } from "./session-schema";
import type { ControlMessage } from "./terminal-schema";
import { inputFrames, reconnectDelay } from "./terminal-stream";

export type LinkState = "connecting" | "open" | "closed";

export interface ChannelSocket {
  binaryType: BinaryType;
  readyState: number;
  onopen: ((event: Event) => unknown) | null;
  onmessage: ((event: MessageEvent) => unknown) | null;
  onclose: ((event: CloseEvent) => unknown) | null;
  send(data: string | Uint8Array<ArrayBuffer>): void;
  close(): void;
}

export interface TerminalLine {
  write(input: Uint8Array<ArrayBuffer>): void;
  control(message: PageControl): void;
  close(): void;
}

export interface TerminalEvents {
  opened(line: TerminalLine): void;
  data(bytes: Uint8Array<ArrayBuffer>): void;
  control(message: ControlMessage): void;
  lost(): void;
  closed(reason: "exited" | "gone"): void;
}

export interface ChannelEvents {
  connect(): ChannelSocket;
  onState(state: LinkState): void;
  onMachines(machines: Machine[]): void;
  onSessions(machine: string, sessions: Session[]): void;
  onDown?(): void;
}

const headerSize = 4;
const socketOpen = 1;
// The hub writes at least every 15 seconds.
const silenceLimit = 40_000;

export function channelUrl(origin: string): string {
  const url = new URL("/api/channel", origin);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}

export function binaryFrame(
  channel: number,
  payload: Uint8Array<ArrayBuffer>,
): Uint8Array<ArrayBuffer> {
  const frame = new Uint8Array(headerSize + payload.length);
  new DataView(frame.buffer).setUint32(0, channel);
  frame.set(payload, headerSize);
  return frame;
}

export function readBinaryFrame(
  frame: ArrayBuffer,
): { channel: number; bytes: Uint8Array<ArrayBuffer> } | undefined {
  if (frame.byteLength < headerSize) return undefined;
  return {
    channel: new DataView(frame).getUint32(0),
    bytes: new Uint8Array(frame, headerSize),
  };
}

export function hubFrameOf(text: string): HubFrame | undefined {
  try {
    return hubFrameSchema.safeParse(JSON.parse(text)).data;
  } catch {
    return undefined;
  }
}

interface Line {
  machine: string;
  terminal: string;
  events: TerminalEvents;
  handle: TerminalLine;
  channel?: number;
  // The hub has not yet said that the machine's stream is up.
  pending: boolean;
  attempt: number;
  retry?: ReturnType<typeof setTimeout>;
}

export type Channel = ReturnType<typeof createChannel>;

export function createChannel(events: ChannelEvents) {
  const lines = new Set<Line>();
  const open = new Map<number, Line>();
  let socket: ChannelSocket | undefined;
  let retry: ReturnType<typeof setTimeout> | undefined;
  let silence: ReturnType<typeof setTimeout> | undefined;
  let attempt = 0;
  let lastChannel = 0;
  let stopped = false;

  const send = (frame: string | Uint8Array<ArrayBuffer>) => {
    if (socket?.readyState === socketOpen) socket.send(frame);
  };
  const sendJson = (frame: unknown) => send(JSON.stringify(frame));

  function openLine(line: Line) {
    if (socket?.readyState !== socketOpen || !lines.has(line)) return;
    // A number is never used twice: frames still on their way for the old one must not reach the new one.
    lastChannel += 1;
    line.channel = lastChannel;
    line.pending = true;
    open.set(lastChannel, line);
    sendJson({
      type: "open",
      channel: lastChannel,
      machine: line.machine,
      terminal: line.terminal,
    });
  }

  function drop(line: Line) {
    clearTimeout(line.retry);
    if (line.channel !== undefined) open.delete(line.channel);
    line.channel = undefined;
  }

  function readText(text: string) {
    const frame = hubFrameOf(text);
    if (!frame || frame.type === "alive") return;
    if (frame.type === "machines") return events.onMachines(frame.machines);
    if (frame.type === "sessions")
      return events.onSessions(frame.machine, frame.sessions);
    const line = open.get(frame.channel);
    if (!line) return;
    if (frame.type === "control") {
      // The first frame of a stream is proof that the terminal is reached; a request that is only
      // sent may still be answered by "retry", and the screen must not be wiped for that.
      if (line.pending) {
        line.pending = false;
        line.events.opened(line.handle);
      }
      if (frame.message.type === "ready") line.attempt = 0;
      return line.events.control(frame.message);
    }
    drop(line);
    if (frame.reason === "retry") {
      line.events.lost();
      line.retry = setTimeout(
        () => openLine(line),
        reconnectDelay(line.attempt),
      );
      line.attempt += 1;
      return;
    }
    lines.delete(line);
    line.events.closed(frame.reason);
  }

  function connect() {
    const opened = events.connect();
    socket = opened;
    opened.binaryType = "arraybuffer";
    // A network that vanishes closes nothing: only the hub's silence tells.
    const heard = () => {
      clearTimeout(silence);
      silence = setTimeout(() => {
        lose(opened);
        opened.close();
      }, silenceLimit);
    };
    heard();
    opened.onopen = () => {
      if (socket !== opened) return;
      heard();
      attempt = 0;
      events.onState("open");
      for (const line of lines) openLine(line);
    };
    opened.onmessage = (event: MessageEvent<string | ArrayBuffer>) => {
      if (socket !== opened) return;
      heard();
      if (typeof event.data === "string") return readText(event.data);
      const frame = readBinaryFrame(event.data);
      if (frame) open.get(frame.channel)?.events.data(frame.bytes);
    };
    opened.onclose = () => lose(opened);
  }

  function lose(lost: ChannelSocket) {
    if (stopped || socket !== lost) return;
    socket = undefined;
    clearTimeout(silence);
    for (const line of lines) {
      drop(line);
      line.events.lost();
    }
    events.onState("closed");
    events.onDown?.();
    retry = setTimeout(connect, reconnectDelay(attempt));
    attempt += 1;
  }

  return {
    start() {
      events.onState("connecting");
      connect();
    },

    stop() {
      stopped = true;
      clearTimeout(retry);
      clearTimeout(silence);
      for (const line of lines) drop(line);
      lines.clear();
      socket?.close();
    },

    reconnectNow() {
      if (stopped || retry === undefined) return;
      if (socket && socket.readyState <= socketOpen) return;
      clearTimeout(retry);
      connect();
    },

    openTerminal(
      machine: string,
      terminal: string,
      terminalEvents: TerminalEvents,
    ): TerminalLine {
      const line: Line = {
        machine,
        terminal,
        events: terminalEvents,
        pending: false,
        attempt: 0,
        handle: {
          write(input) {
            if (line.channel === undefined) return;
            for (const part of inputFrames(input))
              send(binaryFrame(line.channel, part));
          },
          control(message) {
            if (line.channel === undefined) return;
            sendJson({ type: "control", channel: line.channel, message });
          },
          close() {
            if (line.channel !== undefined)
              sendJson({ type: "close", channel: line.channel });
            drop(line);
            lines.delete(line);
          },
        },
      };
      lines.add(line);
      openLine(line);
      return line.handle;
    },
  };
}
