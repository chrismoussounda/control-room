import { useCallback } from "react";
import { useParentTab } from "react-resizable-panels";
import { closeTab, replaceTab } from "@/lib/desk-model";
import { tabId } from "@/lib/desk-tabs";
import { changeDesk, useDeskStore } from "@/stores/desk";

// Without a tab, the pane is the one of an empty desk.
export function useDeskPane(tab?: string) {
  const parent = useParentTab();
  const isActive = useCallback(
    () => !parent || parent.getTabsetId() === useDeskStore.getState().active,
    [parent],
  );
  const active = useDeskStore(isActive);
  const close = useCallback(
    () => changeDesk((desk) => (tab ? closeTab(desk, tab) : desk)),
    [tab],
  );
  const openTerminal = useCallback(
    (machineId: string, id: string) =>
      changeDesk((desk) =>
        replaceTab(desk, tab, {
          id: tabId("terminals", machineId, id),
          data: null,
        }),
      ),
    [tab],
  );
  return { active, isActive, close, openTerminal };
}
