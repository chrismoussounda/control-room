export interface HandoffPart {
  title: string;
  text: string;
  parts: HandoffPart[];
}

const pageSize = 3_000;
const fence = /^\s*(```|~~~)/;

export function partsOf(text: string): HandoffPart[] {
  const lines = text.split(/\r?\n/);
  const first = lines.findIndex((line) => line.trim() !== "");
  const isTitled = /^#\s/.test(lines[first] ?? "");
  return cut(
    lines.slice(isTitled ? first + 1 : 0),
    /^#{1,2}\s+(.+?)\s*#*$/,
  ).map(({ title, text }) => {
    const parts = cut(text.split("\n"), /^###\s+(.+?)\s*#*$/);
    return {
      title,
      text,
      parts:
        parts.length > 1 ? parts.map((one) => ({ ...one, parts: [] })) : [],
    };
  });
}

function cut(lines: string[], heading: RegExp) {
  const found: { title: string; lines: string[] }[] = [
    { title: "", lines: [] },
  ];
  let inCode = false;
  for (const line of lines) {
    if (fence.test(line)) inCode = !inCode;
    const title = inCode ? undefined : heading.exec(line)?.[1];
    if (title) found.push({ title, lines: [] });
    else found[found.length - 1].lines.push(line);
  }
  return found
    .map(({ title, lines }) => ({ title, text: lines.join("\n").trim() }))
    .filter(({ title, text }) => title || text);
}

export function pagesOf(text: string): string[] {
  const pages: string[] = [];
  let page = "";
  let inCode = false;
  for (const line of text.split("\n")) {
    if (fence.test(line)) inCode = !inCode;
    // A list of long lines has no blank line to cut at.
    const canCut = !inCode && (line === "" || /^([-*]|\d+\.)\s/.test(line));
    if (canCut && page.length > pageSize) {
      pages.push(page);
      page = "";
    }
    page += `${line}\n`;
  }
  if (page.trim() || pages.length === 0) pages.push(page);
  return pages;
}

export interface Found {
  title: string;
  text: string;
  line: string;
}

export function searchParts(parts: HandoffPart[], wanted: string): Found[] {
  const word = wanted.trim().toLocaleLowerCase();
  if (!word) return [];
  const holds = (text: string) => text.toLocaleLowerCase().includes(word);
  const look = (part: HandoffPart, above: string): Found[] => {
    const title = [above, part.title].filter(Boolean).join(" › ");
    if (part.parts.length > 0)
      return part.parts.flatMap((inner) => look(inner, title));
    const line = part.text.split("\n").find(holds);
    return line !== undefined || holds(title)
      ? [{ title, text: part.text, line: around(line ?? "", word) }]
      : [];
  };
  return parts.flatMap((part) => look(part, ""));
}

function around(line: string, word: string): string {
  const plain = line.replace(/[*`]/g, "");
  const from = Math.max(0, plain.toLocaleLowerCase().indexOf(word) - 50);
  const cut = plain.slice(from, from + 160);
  return `${from > 0 ? "…" : ""}${cut}${from + 160 < plain.length ? "…" : ""}`;
}
