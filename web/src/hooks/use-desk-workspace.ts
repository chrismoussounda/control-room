import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  type KeyboardMoveAnnouncementArgs,
  useWorkspaceRef,
} from "react-resizable-panels";
import { afterChange, type DeskModel } from "@/lib/desk-model";
import { useDeskStore } from "@/stores/desk";

export function useDeskWorkspace() {
  const { t } = useTranslation();
  const workspaceRef = useWorkspaceRef<null>();
  const [defaultModel] = useState(() => useDeskStore.getState().model);

  useEffect(() => {
    useDeskStore.setState({
      show: ({ model }) => void workspaceRef.current?.setModel(model),
    });
    return () => {
      useDeskStore.setState({ show: null });
    };
  }, [workspaceRef]);

  const onModelChanged = useCallback(
    (model: DeskModel) =>
      useDeskStore.setState((before) => afterChange(before, model)),
    [],
  );

  const activate = useCallback((event: { target: EventTarget }) => {
    if (!(event.target instanceof Element)) return;
    // Closing a tab of another pane leaves the reader where they are.
    if (event.target.closest("[data-closes-tab]")) return;
    const pane = event.target.closest<HTMLElement>("[data-tabset-id]");
    if (pane) useDeskStore.setState({ active: pane.dataset.tabsetId });
  }, []);

  const announceMove = useCallback(
    ({
      type,
      tab,
      target,
      targetCount,
      targetIndex,
    }: KeyboardMoveAnnouncementArgs<null, unknown>) => {
      const name = tab.title ?? t("desk.newTab");
      if (type === "target" && target) {
        const place =
          "region" in target
            ? target.region
            : "edge" in target
              ? target.edge
              : "tabs";
        return t("desk.move.target", {
          number: targetIndex + 1,
          count: targetCount,
          place: t(`desk.move.places.${place}`),
        });
      }
      if (type === "start" && targetCount === 0)
        return t("desk.move.impossible", { name });
      return type === "target" ? "" : t(`desk.move.${type}`, { name });
    },
    [t],
  );

  return { workspaceRef, defaultModel, onModelChanged, activate, announceMove };
}
