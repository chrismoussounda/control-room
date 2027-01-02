import type {
  TabsetNode,
  WorkspaceModel,
  WorkspaceNode,
} from "react-resizable-panels";
import { type DeskTab, isStart, startTab } from "./desk-tabs";

export type DeskModel = WorkspaceModel<null>;
export type DeskPane = TabsetNode<null>;
type Node = WorkspaceNode<null>;

export interface Desk {
  model: DeskModel;
  active: string;
}

export const sideBySideMost = 6;

export const emptyDesk: Desk = {
  model: { version: 1, root: { type: "tabset", id: "first", tabs: [] } },
  active: "first",
};

function panesIn(node: Node): DeskPane[] {
  return node.type === "tabset" ? [node] : node.children.flatMap(panesIn);
}

export const panesOf = (model: DeskModel): DeskPane[] => [
  ...panesIn(model.root),
  ...(model.floating ?? []),
];

const paneWith = (model: DeskModel, tab: string | undefined) =>
  panesOf(model).find(({ tabs }) => tabs.some(({ id }) => id === tab));

export function activePane({ model, active }: Desk): DeskPane {
  const panes = panesOf(model);
  return panes.find(({ id }) => id === active) ?? panes[0];
}

const shownIn = (pane: DeskPane) => pane.selectedId ?? pane.tabs[0]?.id;

export const shownTab = (desk: Desk): string | undefined =>
  shownIn(activePane(desk));

export const titleOf = (desk: Desk, tab: string | undefined) =>
  paneWith(desk.model, tab)?.tabs.find(({ id }) => id === tab)?.title;

function change(
  node: Node,
  id: string,
  to: (pane: DeskPane) => Node | undefined,
): Node | undefined {
  if (node.type === "tabset") return node.id === id ? to(node) : node;
  const children = node.children
    .map((child) => change(child, id, to))
    .filter((child) => child !== undefined);
  if (children.length === 0) return undefined;
  if (children.length === 1) return { ...children[0], size: node.size };
  return { ...node, children };
}

function changePane(
  model: DeskModel,
  id: string,
  to: (pane: DeskPane) => Node | undefined,
): DeskModel {
  return {
    ...model,
    root: change(model.root, id, to) ?? emptyDesk.model.root,
  };
}

// A maximised pane would hide the one that is opened.
function uncover(desk: Desk): Desk {
  const { maximizedTabsetId, ...model } = desk.model;
  return maximizedTabsetId && maximizedTabsetId !== desk.active
    ? { ...desk, model }
    : desk;
}

export function openTab(desk: Desk, tab: DeskTab): Desk {
  const holder = paneWith(desk.model, tab.id);
  const pane = holder ?? activePane(desk);
  const { maximizedTabsetId } = desk.model;
  if (
    desk.active === holder?.id &&
    shownIn(holder) === tab.id &&
    (!maximizedTabsetId || maximizedTabsetId === holder.id)
  )
    return desk;
  const model = changePane(desk.model, pane.id, (pane) => {
    if (holder) return { ...pane, selectedId: tab.id };
    const shown = shownIn(pane);
    const at = pane.tabs.findIndex(({ id }) => id === shown);
    const replaces = shown !== undefined && isStart(shown);
    return {
      ...pane,
      tabs: pane.tabs.toSpliced(replaces ? at : at + 1, Number(replaces), tab),
      selectedId: tab.id,
    };
  });
  return uncover({ model, active: pane.id });
}

export function closeTab(desk: Desk, tab: string): Desk {
  const pane = paneWith(desk.model, tab);
  if (!pane) return desk;
  const tabs = pane.tabs.filter(({ id }) => id !== tab);
  const at = pane.tabs.findIndex(({ id }) => id === tab);
  const recent = pane.recentTabIds?.find((id) =>
    tabs.some((one) => one.id === id),
  );
  const next = recent ?? tabs[Math.min(at, tabs.length - 1)]?.id;
  const { maximizedTabsetId, ...model } = changePane(
    desk.model,
    pane.id,
    (pane) =>
      tabs.length === 0
        ? undefined
        : {
            ...pane,
            tabs,
            selectedId: shownIn(pane) === tab ? next : pane.selectedId,
          },
  );
  const large = panesOf(model).some(({ id }) => id === maximizedTabsetId);
  return afterChange(desk, large ? { ...model, maximizedTabsetId } : model);
}

// Takes the place of a tab; once that one is gone, waits behind what the reader opened since.
export function replaceTab(
  desk: Desk,
  old: string | undefined,
  tab: DeskTab,
): Desk {
  const pane = old === undefined ? undefined : paneWith(desk.model, old);
  if (paneWith(desk.model, tab.id)) return desk;
  if (!pane) {
    const { id, tabs } = activePane(desk);
    if (tabs.length === 0) return openTab(desk, tab);
    return {
      ...desk,
      model: changePane(desk.model, id, (pane) => ({
        ...pane,
        tabs: [...pane.tabs, tab],
      })),
    };
  }
  const model = changePane(desk.model, pane.id, (pane) => ({
    ...pane,
    tabs: pane.tabs.map((one) => (one.id === old ? tab : one)),
    selectedId: shownIn(pane) === old ? tab.id : pane.selectedId,
  }));
  return { ...desk, model };
}

function freeName(taken: string[], name: (number: number) => string) {
  let number = 1;
  while (taken.includes(name(number))) number += 1;
  return name(number);
}

export function openBeside(desk: Desk, tab: DeskTab): Desk {
  const pane = activePane(desk);
  const shown = shownIn(pane);
  const holder = paneWith(desk.model, tab.id);
  const alone = pane.tabs.length === 1 && shown === tab.id;
  if (shown === undefined || isStart(shown) || alone) return openTab(desk, tab);
  if (holder && holder.id !== pane.id) return openTab(desk, tab);

  const kept = pane.tabs.filter(({ id }) => id !== tab.id);
  const left: DeskPane = {
    ...pane,
    tabs: kept,
    selectedId: shown === tab.id ? kept[0].id : shown,
  };
  const ids = nodeIds(desk.model.root);
  const right: DeskPane = {
    type: "tabset",
    id: freeName(ids, (number) => `pane-${number}`),
    tabs: [tab],
    selectedId: tab.id,
  };
  const model = {
    ...desk.model,
    root: splitRight(desk.model.root, left, right, ids),
  };
  return uncover({ model, active: right.id });
}

const nodeIds = (node: Node): string[] =>
  node.type === "tabset"
    ? [node.id]
    : [node.id, ...node.children.flatMap(nodeIds)];

function splitRight(
  node: Node,
  left: DeskPane,
  right: DeskPane,
  ids: string[],
): Node {
  if (node.type === "tabset") {
    if (node.id !== left.id) return node;
    return {
      type: "split",
      id: freeName(ids, (number) => `split-${number}`),
      orientation: "horizontal",
      size: node.size,
      children: [
        { ...left, size: 50 },
        { ...right, size: 50 },
      ],
    };
  }
  const at = node.children.findIndex(({ id }) => id === left.id);
  if (at < 0 || node.orientation === "vertical")
    return {
      ...node,
      children: node.children.map((child) =>
        splitRight(child, left, right, ids),
      ),
    };
  const { size } = node.children[at];
  const half = typeof size === "number" ? size / 2 : undefined;
  const others =
    half === undefined
      ? node.children.map((child) => ({ ...child, size: undefined }))
      : node.children;
  return {
    ...node,
    children: others.toSpliced(
      at,
      1,
      { ...left, size: half },
      { ...right, size: half },
    ),
  };
}

export interface Room {
  columns: number;
  rows: number;
}

function columnsFor(count: number, { columns, rows }: Room) {
  const wanted = count === 4 && rows > 1 ? 2 : 3;
  return Math.min(count, wanted, columns);
}

// What finds no room of its own, and the tabs that were open, wait behind the panes.
export function sideBySide(desk: Desk, tabs: DeskTab[], room: Room): Desk {
  if (tabs.length === 0) return desk;
  const shown = tabs.slice(
    0,
    Math.min(sideBySideMost, Math.min(3, room.columns) * room.rows),
  );
  const behind = [
    ...tabs.slice(shown.length),
    ...panesOf(desk.model)
      .flatMap((pane) => pane.tabs)
      .filter(({ id }) => !isStart(id) && !tabs.some((tab) => tab.id === id)),
  ];
  const count = columnsFor(shown.length, room);
  const panes = shown.map((tab, index): DeskPane => ({
    type: "tabset",
    id: `pane-${index + 1}`,
    tabs: [tab, ...behind.filter((_, at) => at % shown.length === index)],
    selectedId: tab.id,
  }));
  const columns = Array.from({ length: count }, (_, column): Node => {
    const rows = panes.filter((_, index) => index % count === column);
    return rows.length === 1
      ? rows[0]
      : {
          type: "split",
          id: `column-${column + 1}`,
          orientation: "vertical",
          children: rows,
        };
  });
  const root: Node =
    columns.length === 1
      ? columns[0]
      : {
          type: "split",
          id: "row",
          orientation: "horizontal",
          children: columns,
        };
  return { model: { version: 1, root }, active: panes[0].id };
}

export function openStart(desk: Desk, pane: string): Desk {
  const taken = panesOf(desk.model)
    .flatMap(({ tabs }) => tabs)
    .map(({ id }) => id);
  let number = 1;
  while (taken.includes(startTab(number).id)) number += 1;
  return openTab({ ...desk, active: pane }, startTab(number));
}

// A tab dropped in another pane takes the reader along.
export function afterChange(before: Desk, model: DeskModel): Desk {
  const panes = panesOf(model);
  const was = activePane(before);
  const at = panesOf(before.model).findIndex(({ id }) => id === was.id);
  const active =
    paneWith(model, shownTab(before)) ??
    panes.find(({ id }) => id === was.id) ??
    panes[Math.min(at, panes.length - 1)];
  return { model, active: active.id };
}
