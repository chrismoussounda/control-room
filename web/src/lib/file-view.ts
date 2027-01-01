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

export function linesOf(text: string, pages: number) {
  const lines = text.replace(/\r?\n$/, "").split(/\r?\n/);
  return {
    shown: lines
      .slice(0, pages * linesAtOnce)
      .map((line) =>
        line.length > longestLine ? `${line.slice(0, longestLine)}…` : line,
      ),
    left: Math.max(0, lines.length - pages * linesAtOnce),
  };
}
