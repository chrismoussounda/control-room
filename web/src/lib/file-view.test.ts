import { expect, it } from "vitest";
import {
  contentOf,
  isMarkdown,
  joinPath,
  linesOf,
  rangeAround,
  withMoreAfter,
  withMoreBefore,
} from "./file-view";

const bytes = (text: string) => new TextEncoder().encode(text);

it("tells what can be shown of a file", () => {
  expect(contentOf("a/photo.PNG", bytes("x"))).toEqual({
    kind: "picture",
    type: "image/png",
  });
  expect(contentOf("drawing.svg", bytes("<svg>"))).toEqual({
    kind: "text",
    text: "<svg>",
  });
  expect(contentOf("app.exe", new Uint8Array([77, 90, 0]))).toEqual({
    kind: "other",
  });
  expect(contentOf("été.txt", bytes("été"))).toEqual({
    kind: "text",
    text: "été",
  });
  expect(isMarkdown("docs/README.md")).toBe(true);
  expect(joinPath("", "a")).toBe("a");
});

it("shows a long text a part at a time", () => {
  const long = "x\n".repeat(1_000);
  const first = rangeAround();
  expect(linesOf(long, first)).toMatchObject({ before: 0, left: 600 });
  expect(linesOf("x".repeat(1_000_000), first).shown[0]?.text).toHaveLength(
    5_001,
  );
  const whole = linesOf(long, withMoreAfter(withMoreAfter(first)));
  expect(whole.left).toBe(0);
  expect(whole.shown).toHaveLength(1_000);
});

it("shows only the lines around the one that was found", () => {
  const long = "x\n".repeat(150_000);
  const range = rangeAround(100_000);
  const around = linesOf(long, range);
  expect(around.shown).toHaveLength(400);
  expect(around.shown[200]?.number).toBe(100_000);
  expect(around.before + around.shown.length + around.left).toBe(150_000);
  expect(linesOf(long, withMoreBefore(range)).shown[0]?.number).toBe(99_400);
  expect(linesOf("x\ny", range).shown).toHaveLength(2);
  const shorter = "x\n".repeat(1_000);
  expect(linesOf(shorter, range).left).toBe(600);
  expect(linesOf(shorter, withMoreAfter(range)).left).toBe(200);
});
