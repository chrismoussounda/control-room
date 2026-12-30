type TextNode = { value?: string; children?: unknown[] };

export function nodeText(node: TextNode | undefined): string {
  if (!node) return "";
  return (
    node.value ??
    (node.children ?? []).map((child) => nodeText(child as TextNode)).join("")
  );
}
