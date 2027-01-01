const limit = 80;

export function shortText(text: string): string {
  const line = [...text.trim().replace(/\s+/g, " ")];
  return line.length > limit
    ? `${line.slice(0, limit).join("").trimEnd()}…`
    : line.join("");
}
