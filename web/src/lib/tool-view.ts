import type { Message } from "./message-schema";

export type DiffLine = {
  change: "added" | "removed" | "same" | "gap";
  number?: number;
  text: string;
};

export type ToolView = {
  name: string;
  target: string;
  command: string;
  diff: DiffLine[];
  // The long text a tool was given: a prompt, a file's content.
  text: string;
  fields: { name: string; value: string }[];
  output: string;
};

const shells = ["Bash", "PowerShell"];

export function toolView(
  message: Message,
  result: Message | undefined,
  folder: string,
): ToolView {
  const input = new Map(message.input.map(({ name, value }) => [name, value]));
  const take = (name: string) => {
    const value = input.get(name) ?? "";
    input.delete(name);
    return value;
  };
  const view: ToolView = {
    name: toolName(message.tool ?? ""),
    target: message.summary,
    command: "",
    diff: [],
    text: "",
    fields: [],
    output: result?.text ?? "",
  };
  const tool = message.tool ?? "";
  if (shells.includes(tool)) {
    view.command = take("command");
    view.target = oneLine(
      take("description") || view.command || message.summary,
    );
  } else if (tool === "Read") {
    view.target = shortPath(take("file_path") || message.summary, folder);
  } else if (tool === "Edit" || tool === "Write") {
    view.target = shortPath(take("file_path") || message.summary, folder);
    const before = take("old_string");
    const after = take("new_string");
    const content = take("content");
    view.diff = result?.patch.length
      ? patchLines(result.patch)
      : tool === "Edit"
        ? [...changed("removed", before), ...changed("added", after)]
        : changed("added", content);
    if (input.get("replace_all") === "false") input.delete("replace_all");
    if (result && !result.error) view.output = "";
  } else if (tool === "Grep" || tool === "Glob") {
    const path = shortPath(take("path"), folder);
    view.target = [take("pattern") || message.summary, path]
      .filter(Boolean)
      .join(" · ");
  } else if (tool === "Agent" || tool === "Task") {
    view.target = take("description") || view.target;
    view.text = take("prompt");
  }
  view.fields = [...input].map(([name, value]) => ({ name, value }));
  return view;
}

export function toolName(tool: string): string {
  const [prefix, server, ...name] = tool.split("__");
  return prefix === "mcp" && name.length > 0
    ? `${server.replace(/^(claude_ai|plugin)_/, "").replaceAll("_", " ")} · ${name.join(" ").replaceAll("_", " ")}`
    : tool;
}

export function shortPath(path: string, folder: string): string {
  const unified = path.replaceAll("\\", "/");
  const root = folder.replaceAll("\\", "/").replace(/\/$/, "") + "/";
  if (folder && `${unified}/`.toLowerCase() === root.toLowerCase()) return "";
  return folder && unified.toLowerCase().startsWith(root.toLowerCase())
    ? unified.slice(root.length)
    : path;
}

export function firstLines(text: string, count: number) {
  const lines = textLines(text);
  return {
    lines: lines.slice(0, count),
    more: Math.max(lines.length - count, 0),
  };
}

export function textLines(text: string): string[] {
  const whole = text.replace(/\n$/, "");
  return whole === "" ? [] : whole.split("\n");
}

function oneLine(text: string): string {
  return text.trim().replace(/\s+/g, " ");
}

function changed(change: "added" | "removed", text: string): DiffLine[] {
  return textLines(text).map((line) => ({ change, text: line }));
}

function patchLines(patch: Message["patch"]): DiffLine[] {
  return patch.flatMap(({ oldStart, newStart, lines }, index) => {
    let before = oldStart;
    let after = newStart;
    const hunk = lines.map((line): DiffLine => {
      const text = line.slice(1);
      if (line.startsWith("+"))
        return { change: "added", number: after++, text };
      if (line.startsWith("-"))
        return { change: "removed", number: before++, text };
      // "\ No newline at end of file" is no line of the file.
      if (line.startsWith("\\")) return { change: "gap", text };
      before++;
      return { change: "same", number: after++, text };
    });
    return index > 0 ? [{ change: "gap", text: "…" }, ...hunk] : hunk;
  });
}
