// A drawing (svg) is left out: it can hold a program.
const pictures: Record<string, string> = {
  png: "image/png",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  gif: "image/gif",
  webp: "image/webp",
};
const linesAtOnce = 400;
const longestLine = 5_000;

export const joinPath = (folder: string, name: string) =>
  folder ? `${folder}/${name}` : name;

export const lastName = (path: string) => path.split("/").at(-1) ?? path;

const extension = (path: string) =>
  lastName(path).split(".").at(-1)?.toLowerCase() ?? "";

export const isMarkdown = (path: string) =>
  ["md", "markdown"].includes(extension(path));

export function byFile<T extends { file: string }>(matches: T[]) {
  const files = new Map<string, T[]>();
  for (const match of matches) {
    files.set(match.file, [...(files.get(match.file) ?? []), match]);
  }
  return [...files].map(([file, lines]) => ({ file, lines }));
}

export type FileContent =
  | { kind: "picture"; type: string }
  | { kind: "text"; text: string }
  | { kind: "other" };

export function contentOf(path: string, bytes: Uint8Array): FileContent {
  const type = pictures[extension(path)];
  if (type) return { kind: "picture", type };
  if (bytes.subarray(0, 8_000).includes(0)) return { kind: "other" };
  return { kind: "text", text: new TextDecoder().decode(bytes) };
}

export interface LineRange {
  from: number;
  to: number;
}

export function rangeAround(line = 1): LineRange {
  const from = Math.max(0, line - 1 - linesAtOnce / 2);
  return { from, to: from + linesAtOnce };
}

export const withMoreBefore = ({ from, to }: LineRange): LineRange => ({
  from: Math.max(0, from - linesAtOnce),
  to,
});

export const withMoreAfter = ({ from, to }: LineRange): LineRange => ({
  from,
  to: to + linesAtOnce,
});

export function linesOf(text: string, range: LineRange) {
  const lines = text.replace(/\r?\n$/, "").split(/\r?\n/);
  // The file can have become shorter since its line was found.
  const from = range.from < lines.length ? range.from : 0;
  const to = from + range.to - range.from;
  return {
    shown: lines.slice(from, to).map((line, index) => ({
      number: from + index + 1,
      text: line.length > longestLine ? `${line.slice(0, longestLine)}…` : line,
    })),
    before: from,
    left: Math.max(0, lines.length - to),
  };
}
