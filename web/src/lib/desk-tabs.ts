import type { TabNode } from "react-resizable-panels";

export const paneKinds = [
  "sessions",
  "subagents",
  "terminals",
  "browser",
] as const;
export type PaneKind = (typeof paneKinds)[number];
export type DeskTab = TabNode<null>;

const startPrefix = "start/";

export type Place =
  { kind: PaneKind; machineId: string; id: string } | { kind: "start" };

export const tabId = (kind: PaneKind, machineId: string, id: string) =>
  [kind, machineId, id].map(encodeURIComponent).join("/");

export const startTab = (number: number): DeskTab => ({
  id: `${startPrefix}${number}`,
  data: null,
});

export const isStart = (id: string) => id.startsWith(startPrefix);

export function placeOf(id: string): Place | undefined {
  if (isStart(id)) return { kind: "start" };
  let parts: string[];
  try {
    parts = id.split("/").map(decodeURIComponent);
  } catch {
    return undefined;
  }
  const [kind, machineId, own, ...rest] = parts;
  const known = paneKinds.find((candidate) => candidate === kind);
  if (!known || !machineId || !own || rest.length > 0) return undefined;
  return { kind: known, machineId, id: own };
}

export function tabOfPath(path: string): string | undefined {
  const [, machines, machineId, kind, id, ...rest] = path
    .replace(/\/+$/, "")
    .split("/");
  const known = paneKinds.find((candidate) => candidate === kind);
  if (machines !== "machines" || !known || !machineId || !id || rest.length > 0)
    return undefined;
  return tabId(known, decodeURIComponent(machineId), decodeURIComponent(id));
}

export const isDeskPath = (path: string) =>
  path === "/" || tabOfPath(path) !== undefined;

export function linkTo(id: string | undefined) {
  const place = id === undefined ? undefined : placeOf(id);
  if (!place || place.kind === "start") return { to: "/" as const };
  return {
    to: `/machines/$machineId/${place.kind}/$id` as const,
    params: { machineId: place.machineId, id: place.id },
  };
}
