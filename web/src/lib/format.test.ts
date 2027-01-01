import { describe, expect, it } from "vitest";
import {
  duration,
  enrolCommand,
  folderName,
  hostOf,
  since,
  size,
  thousands,
} from "./format";

const now = new Date("2026-12-25T12:00:00Z");
const ago = (ms: number) => new Date(now.getTime() - ms);

describe("since", () => {
  it.each([
    [30_000, { unit: "now" }],
    [12 * 60_000, { unit: "minutes", minutes: 12 }],
    [59 * 60_000 + 59_000, { unit: "minutes", minutes: 59 }],
    [3 * 3_600_000 + 5 * 60_000, { unit: "hours", hours: 3, minutes: 5 }],
    [50 * 3_600_000, { unit: "days", days: 2 }],
    [-5_000, { unit: "now" }],
  ])("%d ms ago", (elapsed, expected) => {
    expect(since(now, ago(elapsed))).toEqual(expected);
  });

  it("is unknown for a missing date", () => {
    expect(since(now, new Date(0))).toEqual({ unit: "unknown" });
  });
});

describe("thousands", () => {
  it.each([
    [176_709, 177],
    [9_400, 9],
    [400, 0],
    [0, null],
  ])("%d tokens", (tokens, expected) => {
    expect(thousands(tokens)).toBe(expected);
  });
});

describe("size", () => {
  const gigabyte = 1024 ** 3;

  it.each([
    [0, "en", { value: "0", unit: "megabytes" }],
    [929 * 1024 ** 2, "en", { value: "929", unit: "megabytes" }],
    [gigabyte - 1, "en", { value: "1", unit: "gigabytes" }],
    [4.68 * gigabyte, "fr", { value: "4,7", unit: "gigabytes" }],
    [476.3 * gigabyte, "en", { value: "476", unit: "gigabytes" }],
  ])("%d bytes in %s", (bytes, language, expected) => {
    expect(size(bytes, language)).toEqual(expected);
    expect(size(2_500, "en")).toEqual({ value: "3", unit: "kilobytes" });
  });
});

describe("folderName", () => {
  it.each([
    ["C:\\Users\\me\\projects\\shop", "shop"],
    ["/home/me/projects/shop/", "shop"],
    ["shop", "shop"],
    ["", ""],
  ])("%s", (path, expected) => {
    expect(folderName(path)).toBe(expected);
  });
});

describe("enrolCommand", () => {
  it("is the command to run on the machine to enrol", () => {
    expect(enrolCommand("https://hub.example", "ABCD-1234")).toBe(
      "agent enrol -hub https://hub.example -code ABCD-1234",
    );
  });
});

it.each([
  [-5, { unit: "seconds", seconds: 0 }],
  [59_999, { unit: "seconds", seconds: 59 }],
  [571_000, { unit: "minutes", minutes: 9, seconds: 31 }],
  [3_840_000, { unit: "hours", hours: 1, minutes: 4 }],
])("splits a duration of %i ms", (ms, expected) => {
  expect(duration(ms)).toEqual(expected);
});

it("names the site of an address, if it has one", () => {
  expect(hostOf("http://localhost:3000/orders")).toBe("localhost:3000");
  expect(hostOf("about:blank")).toBe("");
  expect(hostOf("")).toBe("");
});
