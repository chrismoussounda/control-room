import { useNavigate, useRouter, useRouterState } from "@tanstack/react-router";
import { useMemo } from "react";
import {
  activePane,
  openBeside,
  openStart,
  panesOf,
  shownTab,
  sideBySide,
  sideBySideMost,
} from "@/lib/desk-model";
import {
  type DeskTab,
  isDeskPath,
  linkTo,
  type PaneKind,
  tabId,
} from "@/lib/desk-tabs";
import { groupSessions } from "@/lib/session-order";
import { changeDesk, useDeskStore } from "@/stores/desk";
import { useSessions } from "./use-sessions";

const leastPane = { width: 320, height: 340 };
export const deskMainId = "desk-main";

export function useVisibleTabs(): Set<string> {
  const model = useDeskStore((state) => state.model);
  const onDesk = useRouterState({
    select: ({ location }) => isDeskPath(location.pathname),
  });
  return useMemo(
    () =>
      new Set(
        onDesk
          ? panesOf(model).flatMap(({ selectedId }) => selectedId ?? [])
          : [],
      ),
    [model, onDesk],
  );
}

export function useDeskActions() {
  const navigate = useNavigate();
  const router = useRouter();
  const follow = () => {
    const { model, active } = useDeskStore.getState();
    void navigate({
      ...linkTo(shownTab({ model, active })),
      replace: router.latestLocation.pathname === "/",
    });
  };
  return {
    openBeside(kind: PaneKind, machineId: string, id: string, title?: string) {
      const tab: DeskTab = {
        id: tabId(kind, machineId, id),
        title,
        data: null,
      };
      changeDesk((desk) => openBeside(desk, tab));
      follow();
    },
    openStart(pane?: string) {
      changeDesk((desk) => openStart(desk, pane ?? activePane(desk).id));
      follow();
    },
    arrange(tabs: DeskTab[]) {
      const main = document.getElementById(deskMainId);
      const fitting = (size: number, least: number) =>
        Math.max(1, Math.floor(size / least));
      const room = {
        columns: fitting(
          main?.clientWidth || window.innerWidth,
          leastPane.width,
        ),
        rows: fitting(
          main?.clientHeight || window.innerHeight,
          leastPane.height,
        ),
      };
      changeDesk((desk) => sideBySide(desk, tabs, room));
      follow();
    },
  };
}

export function useSideBySide() {
  const sessions = useSessions();
  const { arrange } = useDeskActions();
  const tabs = new Map(
    groupSessions(sessions.data ?? [])
      .filter(({ group }) => group !== "idle")
      .flatMap(({ sessions }) => sessions)
      .map(({ machine, id, name }): [string, DeskTab] => {
        const tab = tabId("sessions", machine.id, id);
        return [tab, { id: tab, title: name || undefined, data: null }];
      }),
  );
  const count = Math.min(tabs.size, sideBySideMost);
  return { count, show: () => arrange([...tabs.values()]) };
}
