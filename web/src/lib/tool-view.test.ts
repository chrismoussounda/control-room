import { expect, it } from "vitest";
import { messageSchema } from "./message-schema";
import { firstLines, shortPath, toolName, toolView } from "./tool-view";

const at = "2026-12-26T10:00:00Z";

function call(tool: string, input: Record<string, string>, more = {}) {
  return messageSchema.parse({
    id: "1",
    kind: "tool",
    at,
    tool,
    input: Object.entries(input).map(([name, value]) => ({ name, value })),
    ...more,
  });
}

const result = (more: object) =>
  messageSchema.parse({ id: "2", kind: "result", at, ...more });

it("keeps the line breaks of a command and names it by its description", () => {
  const view = toolView(
    call("Bash", { command: "a\nb", description: "Do it", timeout: "5" }),
    result({ text: "ok" }),
    "",
  );

  expect(view).toMatchObject({
    target: "Do it",
    command: "a\nb",
    output: "ok",
    fields: [{ name: "timeout", value: "5" }],
  });
  expect(
    toolView(call("Bash", { command: "a\n b" }), undefined, "").target,
  ).toBe("a b");
});

it("numbers the lines of a patch", () => {
  const view = toolView(
    call("Edit", {
      replace_all: "false",
      file_path: "a.go",
      old_string: "x",
      new_string: "y",
    }),
    result({
      text: "updated",
      patch: [
        { oldStart: 4, newStart: 4, lines: [" k", "-x", "+y", "+z"] },
        { oldStart: 20, newStart: 21, lines: [" m"] },
      ],
    }),
    "",
  );

  expect(view.diff.map(({ change, number }) => [change, number])).toEqual([
    ["same", 4],
    ["removed", 5],
    ["added", 5],
    ["added", 6],
    ["gap", undefined],
    ["same", 21],
  ]);
  expect(view.output).toBe("");
  expect(view.fields).toEqual([]);
});

it("shows what an edit asks for until it is done, and why it failed", () => {
  const edit = call("Edit", {
    file_path: "a",
    old_string: "x",
    new_string: "y",
  });

  expect(toolView(edit, undefined, "").diff).toEqual([
    { change: "removed", text: "x" },
    { change: "added", text: "y" },
  ]);
  expect(
    toolView(edit, result({ text: "not found", error: true }), "").output,
  ).toBe("not found");
});

it.each(["Bash", "Read", "Edit", "Grep"])(
  "names a %s call by its summary when its input is missing",
  (tool) => {
    expect(
      toolView(call(tool, {}, { summary: "go test" }), undefined, "").target,
    ).toBe("go test");
  },
);

it("shows paths from the session's folder", () => {
  expect(shortPath("C:\\work\\bank\\src\\a.go", "c:\\work\\bank")).toBe(
    "src/a.go",
  );
  expect(shortPath("C:\\work\\bank", "C:\\work\\bank")).toBe("");
  expect(shortPath("C:\\work\\bankrupt\\a.go", "C:\\work\\bank")).toBe(
    "C:\\work\\bankrupt\\a.go",
  );
});

it("reads the names of MCP tools", () => {
  expect(toolName("mcp__claude-in-chrome__tabs_context_mcp")).toBe(
    "claude-in-chrome · tabs context mcp",
  );
  expect(toolName("Bash")).toBe("Bash");
});

it("tells how many lines a preview leaves out", () => {
  expect(firstLines("a\nb\nc\n", 2)).toEqual({ lines: ["a", "b"], more: 1 });
  expect(firstLines("", 2)).toEqual({ lines: [], more: 0 });
});
