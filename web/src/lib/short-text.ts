const limit = 80;

// One line for a text that may be a whole script or a long list of files.
export function shortText(text: string): string {
  const line = [...text.trim().replace(/\s+/g, " ")];
  return line.length > limit
    ? `${line.slice(0, limit).join("").trimEnd()}…`
    : line.join("");
}
