import type { DiffLine } from "./tool-view";

export type DiffFile = {
  name: string;
  added: number;
  removed: number;
  // What git says of the file itself: new, renamed, other rights, not text.
  notes: string[];
  lines: DiffLine[];
};

const fileStart = /^diff --git "?a\/.* "?b\/(.*?)"?$/;
const hunkStart = /^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@/;

export function diffFiles(text: string): DiffFile[] {
  const files: DiffFile[] = [];
  let file: DiffFile | undefined;
  let before = 0;
  let after = 0;
  let inHunk = false;
  for (const line of text.replace(/\n$/, "").split("\n")) {
    if (line.startsWith("diff --git ")) {
      const name = fileStart.exec(line)?.[1] ?? line.slice(11);
      file = { name, added: 0, removed: 0, notes: [], lines: [] };
      files.push(file);
      inHunk = false;
      continue;
    }
    if (!file) continue;
    const hunk = hunkStart.exec(line);
    if (hunk) {
      if (inHunk) file.lines.push({ change: "gap", text: "" });
      before = Number(hunk[1]);
      after = Number(hunk[2]);
      inHunk = true;
      continue;
    }
    if (!inHunk) {
      if (!/^(index |--- |\+\+\+ )/.test(line)) file.notes.push(line);
      continue;
    }
    const content = line.slice(1).replace(/\r$/, "");
    if (line.startsWith("+")) {
      file.added++;
      file.lines.push({ change: "added", number: after++, text: content });
    } else if (line.startsWith("-")) {
      file.removed++;
      file.lines.push({ change: "removed", number: before++, text: content });
    } else if (line.startsWith("\\")) {
      file.lines.push({ change: "gap", text: content.trim() });
    } else {
      before++;
      file.lines.push({ change: "same", number: after++, text: content });
    }
  }
  return files;
}
