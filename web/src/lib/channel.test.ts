import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  binaryFrame,
  channelUrl,
  type ChannelSocket,
  createChannel,
  hubFrameOf,
  readBinaryFrame,
  type TerminalEvents,
  type TerminalLine,
} from "./channel";

class FakeSocket implements ChannelSocket {
  binaryType: BinaryType = "blob";
  readyState = 0;
  onopen: ChannelSocket["onopen"] = null;
  onmessage: ChannelSocket["onmessage"] = null;
  onclose: ChannelSocket["onclose"] = null;
  sent: (string | Uint8Array<ArrayBuffer>)[] = [];

  send(data: string | Uint8Array<ArrayBuffer>) {
    this.sent.push(data);
  }

  close() {
    this.drop();
  }

  accept() {
    this.readyState = 1;
    this.onopen?.(new Event("open"));
  }

  drop() {
    this.readyState = 3;
    this.onclose?.(new CloseEvent("close"));
  }

  receive(data: unknown) {
    this.onmessage?.(
      new MessageEvent("message", {
        data:
          typeof data === "object" && !(data instanceof ArrayBuffer)
            ? JSON.stringify(data)
            : data,
      }),
    );
  }

  texts() {
    return this.sent
      .filter((frame) => typeof frame === "string")
      .map((frame) => JSON.parse(frame) as Record<string, unknown>);
  }
}

function setup() {
  const sockets: FakeSocket[] = [];
  const states: string[] = [];
  const onMachines = vi.fn();
  const onSessions = vi.fn();
  const onDown = vi.fn();
  const channel = createChannel({
    connect: () => {
      const socket = new FakeSocket();
      sockets.push(socket);
      return socket;
    },
    onState: (state) => states.push(state),
    onMachines,
    onSessions,
    onDown,
  });
  channel.start();
  return { channel, sockets, states, onMachines, onSessions, onDown };
}

function terminalEvents() {
  const lines: TerminalLine[] = [];
  const events = {
    opened: vi.fn((line: TerminalLine) => void lines.push(line)),
    data: vi.fn(),
    control: vi.fn(),
    lost: vi.fn(),
    closed: vi.fn(),
  } satisfies TerminalEvents;
  return { events, lines };
}

function replay(channel: number) {
  return {
    type: "control",
    channel,
    message: { type: "replay", answer: false },
  };
}

const desk = {
  id: "m1",
  name: "desk",
  online: true,
  createdAt: "2026-12-01T10:00:00Z",
  lastSeenAt: null,
};

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("channelUrl", () => {
  it("points a web socket at the channel of the hub", () => {
    expect(channelUrl("http://localhost:5173")).toBe(
      "ws://localhost:5173/api/channel",
    );
    expect(channelUrl("https://regie.example")).toBe(
      "wss://regie.example/api/channel",
    );
  });
});

describe("binary frames", () => {
  it("carry the channel number in four big-endian bytes before the bytes", () => {
    const frame = binaryFrame(258, new Uint8Array([7, 8]));

    expect([...frame]).toEqual([0, 0, 1, 2, 7, 8]);
    const read = readBinaryFrame(frame.buffer);
    expect(read?.channel).toBe(258);
    expect([...(read?.bytes ?? [])]).toEqual([7, 8]);
  });

  it("are ignored when shorter than the header", () => {
    expect(readBinaryFrame(new ArrayBuffer(3))).toBeUndefined();
  });
});

describe("hubFrameOf", () => {
  it("reads the frames of the hub and ignores anything else", () => {
    expect(
      hubFrameOf('{"type":"closed","channel":2,"reason":"retry"}'),
    ).toEqual({ type: "closed", channel: 2, reason: "retry" });
    expect(
      hubFrameOf(
        '{"type":"control","channel":2,"message":{"type":"exit","code":5}}',
      ),
    ).toEqual({
      type: "control",
      channel: 2,
      message: { type: "exit", code: 5 },
    });
    expect(
      hubFrameOf('{"type":"control","channel":2,"message":{"type":"other"}}'),
    ).toBeUndefined();
    expect(hubFrameOf('{"type":"closed","channel":2}')).toBeUndefined();
    expect(hubFrameOf("not json")).toBeUndefined();
  });
});

describe("createChannel", () => {
  it("passes on the machines and the sessions of each machine", () => {
    const { sockets, states, onMachines, onSessions } = setup();
    sockets[0].accept();

    sockets[0].receive({ type: "machines", machines: [desk] });
    sockets[0].receive({ type: "sessions", machine: "m1", sessions: [] });

    expect(sockets[0].binaryType).toBe("arraybuffer");
    expect(states).toEqual(["connecting", "open"]);
    expect(onMachines.mock.calls[0][0][0]).toMatchObject({
      id: "m1",
      lastSeenAt: null,
    });
    expect(onSessions).toHaveBeenCalledWith("m1", []);
  });

  it("opens a terminal once the link is up and frames what the page sends", () => {
    const { channel, sockets } = setup();
    const { events, lines } = terminalEvents();

    channel.openTerminal("m1", "ab12", events);
    expect(events.opened).not.toHaveBeenCalled();
    sockets[0].accept();

    expect(sockets[0].texts()).toEqual([
      { type: "open", channel: 1, machine: "m1", terminal: "ab12" },
    ]);
    expect(events.opened).not.toHaveBeenCalled();
    sockets[0].receive(replay(1));
    lines[0].control({ type: "resize", cols: 80, rows: 24 });
    lines[0].write(new Uint8Array(20_000));
    expect(sockets[0].texts()[1]).toEqual({
      type: "control",
      channel: 1,
      message: { type: "resize", cols: 80, rows: 24 },
    });
    const binary = sockets[0].sent.filter((frame) => typeof frame !== "string");
    expect(binary.map((frame) => frame.length)).toEqual([16_388, 3_620]);
    expect([...binary[1].subarray(0, 4)]).toEqual([0, 0, 0, 1]);
  });

  it("hands bytes and control messages to the terminal of their channel", () => {
    const { channel, sockets } = setup();
    sockets[0].accept();
    const first = terminalEvents();
    const second = terminalEvents();
    channel.openTerminal("m1", "ab12", first.events);
    channel.openTerminal("m2", "cd34", second.events);

    sockets[0].receive(binaryFrame(2, new Uint8Array([104, 105])).buffer);
    sockets[0].receive({
      type: "control",
      channel: 1,
      message: { type: "ready", answers: true },
    });

    expect(first.events.data).not.toHaveBeenCalled();
    expect([...second.events.data.mock.calls[0][0]]).toEqual([104, 105]);
    expect(first.events.control).toHaveBeenCalledWith({
      type: "ready",
      answers: true,
    });
  });

  it("says once that a terminal is reached, before its first message", () => {
    const { channel, sockets } = setup();
    sockets[0].accept();
    const { events } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);

    sockets[0].receive(replay(1));
    sockets[0].receive({
      type: "control",
      channel: 1,
      message: { type: "ready", answers: true },
    });

    expect(events.opened).toHaveBeenCalledTimes(1);
    expect(events.control).toHaveBeenCalledTimes(2);
    expect(events.opened.mock.invocationCallOrder[0]).toBeLessThan(
      events.control.mock.invocationCallOrder[0],
    );
  });

  it("reopens a terminal the hub asks to retry, under a new number, waiting longer each time", () => {
    const { channel, sockets } = setup();
    sockets[0].accept();
    const { events } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);
    const opens = () => sockets[0].texts().map((frame) => frame.channel);

    sockets[0].receive({ type: "closed", channel: 1, reason: "retry" });
    expect(events.lost).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(999);
    expect(opens()).toEqual([1]);
    vi.advanceTimersByTime(1);
    expect(opens()).toEqual([1, 2]);

    sockets[0].receive({ type: "closed", channel: 2, reason: "retry" });
    vi.advanceTimersByTime(1_999);
    expect(opens()).toEqual([1, 2]);
    vi.advanceTimersByTime(1);
    expect(opens()).toEqual([1, 2, 3]);
    expect(events.opened).not.toHaveBeenCalled();

    sockets[0].receive({
      type: "control",
      channel: 3,
      message: { type: "ready", answers: false },
    });
    expect(events.opened).toHaveBeenCalledTimes(1);
    sockets[0].receive({ type: "closed", channel: 3, reason: "retry" });
    vi.advanceTimersByTime(1_000);
    expect(opens()).toEqual([1, 2, 3, 4]);
  });

  it("forgets a terminal that exited or is gone", () => {
    const { channel, sockets } = setup();
    sockets[0].accept();
    const { events, lines } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);
    sockets[0].receive(replay(1));

    sockets[0].receive({ type: "closed", channel: 1, reason: "gone" });
    lines[0].control({ type: "claim" });
    sockets[0].drop();
    vi.advanceTimersByTime(1_000);
    sockets[1].accept();

    expect(events.closed).toHaveBeenCalledWith("gone");
    expect(events.opened).toHaveBeenCalledTimes(1);
    expect(sockets[0].texts()).toHaveLength(1);
    expect(sockets[1].texts()).toEqual([]);
  });

  it("reconnects from one second to thirty and reopens the terminals", () => {
    const { channel, sockets, states, onDown } = setup();
    sockets[0].accept();
    const { events } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);
    sockets[0].receive(replay(1));

    sockets[0].drop();
    expect(states.at(-1)).toBe("closed");
    expect(onDown).toHaveBeenCalledTimes(1);
    expect(events.lost).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1_000);
    sockets[1].drop();
    vi.advanceTimersByTime(1_999);
    expect(sockets).toHaveLength(2);
    vi.advanceTimersByTime(1);
    expect(sockets).toHaveLength(3);
    for (let failed = 2; failed < 8; failed += 1) {
      sockets[failed].drop();
      vi.advanceTimersByTime(30_000);
    }
    expect(sockets).toHaveLength(9);

    sockets[8].accept();
    expect(states.at(-1)).toBe("open");
    expect(sockets[8].texts()).toEqual([
      { type: "open", channel: 2, machine: "m1", terminal: "ab12" },
    ]);
    sockets[8].receive(replay(2));
    expect(events.opened).toHaveBeenCalledTimes(2);
    sockets[8].drop();
    vi.advanceTimersByTime(1_000);
    expect(sockets).toHaveLength(10);
  });

  it("takes a hub that has gone silent for lost, without waiting for the socket to close", () => {
    const { channel, sockets, states } = setup();
    sockets[0].accept();
    const { events } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);
    sockets[0].close = vi.fn();

    vi.advanceTimersByTime(39_000);
    sockets[0].receive({ type: "alive" });
    vi.advanceTimersByTime(39_000);
    expect(states.at(-1)).toBe("open");
    vi.advanceTimersByTime(1_000);

    expect(states.at(-1)).toBe("closed");
    expect(events.lost).toHaveBeenCalledTimes(1);
    expect(sockets[0].close).toHaveBeenCalledOnce();
    vi.advanceTimersByTime(1_000);
    expect(sockets).toHaveLength(2);
    sockets[0].drop();
    sockets[1].accept();
    expect(states.at(-1)).toBe("open");
    expect(events.lost).toHaveBeenCalledTimes(1);
  });

  it("reconnects at once on demand", () => {
    const { channel, sockets } = setup();
    channel.reconnectNow();
    expect(sockets).toHaveLength(1);

    sockets[0].drop();
    channel.reconnectNow();

    expect(sockets).toHaveLength(2);
    vi.advanceTimersByTime(30_000);
    expect(sockets).toHaveLength(2);
  });

  it("tells the hub when the page closes a terminal, and stops for good", () => {
    const { channel, sockets } = setup();
    sockets[0].accept();
    const { events, lines } = terminalEvents();
    channel.openTerminal("m1", "ab12", events);
    sockets[0].receive(replay(1));

    lines[0].close();
    expect(sockets[0].texts().at(-1)).toEqual({ type: "close", channel: 1 });

    channel.stop();
    vi.advanceTimersByTime(60_000);
    expect(sockets).toHaveLength(1);
  });
});
