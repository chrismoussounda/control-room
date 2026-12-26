import { describe, expect, it } from "vitest";
import { isReport, keySequence, withCtrl } from "./terminal-keys";

const normal = { ctrl: false, applicationCursor: false };

describe("keySequence", () => {
  it("gives what a real keyboard sends", () => {
    expect(keySequence("escape", normal)).toBe("\x1b");
    expect(keySequence("tab", normal)).toBe("\t");
    expect(keySequence("backTab", normal)).toBe("\x1b[Z");
    expect(keySequence("interrupt", normal)).toBe("\x03");
    expect(keySequence("up", normal)).toBe("\x1b[A");
    expect(keySequence("left", normal)).toBe("\x1b[D");
  });

  it("follows the arrow form the program asked for", () => {
    const full = { ctrl: false, applicationCursor: true };
    expect(keySequence("down", full)).toBe("\x1bOB");
    expect(keySequence("tab", full)).toBe("\t");
  });

  it("joins Ctrl to an arrow whatever the form", () => {
    expect(keySequence("right", { ctrl: true, applicationCursor: true })).toBe(
      "\x1b[1;5C",
    );
  });
});

describe("withCtrl", () => {
  it("turns a letter into its control character, in either case", () => {
    expect(withCtrl("r")).toBe("\x12");
    expect(withCtrl("R")).toBe("\x12");
    expect(withCtrl("[")).toBe("\x1b");
    expect(withCtrl(" ")).toBe("\x00");
  });

  it("joins Ctrl to an arrow of a real keyboard", () => {
    expect(withCtrl("\x1b[D")).toBe("\x1b[1;5D");
    expect(withCtrl("\x1bOA")).toBe("\x1b[1;5A");
  });

  it("leaves alone what has no control character", () => {
    expect(withCtrl("é")).toBe("é");
    expect(withCtrl("1")).toBe("1");
    expect(withCtrl("ls")).toBe("ls");
    expect(withCtrl("\r")).toBe("\r");
  });
});

it("tells what the terminal reports from what is typed", () => {
  expect(isReport("\x1b[I")).toBe(true);
  expect(isReport("\x1b[<0;3;4M")).toBe(true);
  expect(isReport("\x1b[12;40R")).toBe(true);
  expect(isReport("\x1b[?62;4c")).toBe(true);
  expect(isReport("\x1b]11;rgb:14/16/1a\x1b\\")).toBe(true);
  expect(isReport("\x1b")).toBe(false);
  expect(isReport("r")).toBe(false);
  expect(isReport("\x1b[D")).toBe(false);
  expect(isReport("\x1b[3~")).toBe(false);
  expect(isReport("\x1b[200~ls\x1b[201~")).toBe(false);
});
