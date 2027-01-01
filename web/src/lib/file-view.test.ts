import { expect, it } from "vitest";
import { contentOf, isMarkdown, joinPath, linesOf } from "./file-view";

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
  expect(linesOf(long, 1)).toMatchObject({ left: 600 });
  expect(linesOf("x".repeat(1_000_000), 1).shown[0]).toHaveLength(5_001);
  expect(linesOf(long, 3).left).toBe(0);
  expect(linesOf(long, 3).shown).toHaveLength(1_000);
});
