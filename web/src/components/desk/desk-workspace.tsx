import { Maximize2, Minimize2, Plus } from "lucide-react";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import {
  Separator,
  TabsetMaximizeButton,
  Workspace,
  type Orientation,
  type TabRenderProps,
} from "react-resizable-panels";
import { useDeskActions } from "@/hooks/use-desk";
import { useDeskRoute } from "@/hooks/use-desk-route";
import { useDeskWorkspace } from "@/hooks/use-desk-workspace";
import type { DeskPane as Pane } from "@/lib/desk-model";
import type { DeskTab } from "@/lib/desk-tabs";
import { cn } from "@/lib/utils";
import { useDeskStore } from "@/stores/desk";
import { DeskPane, EmptyPane } from "./desk-pane";
import { separator } from "./styles";
import { TabLabel } from "./tab-label";

const tool =
  "flex size-8 items-center justify-center text-muted-foreground hover:text-foreground";

function Toolbar({ pane }: { pane: string }) {
  const { t } = useTranslation();
  const { openStart } = useDeskActions();
  return (
    <>
      <button
        type="button"
        aria-label={t("desk.newTab")}
        title={t("desk.newTab")}
        className={tool}
        onClick={() => openStart(pane)}
      >
        <Plus aria-hidden className="size-4" />
      </button>
      <TabsetMaximizeButton
        aria-label={t("desk.maximize")}
        title={({ isMaximized }) =>
          t(isMaximized ? "desk.restore" : "desk.maximize")
        }
        className={tool}
      >
        {({ isMaximized }) =>
          isMaximized ? (
            <Minimize2 aria-hidden className="size-3.5" />
          ) : (
            <Maximize2 aria-hidden className="size-3.5" />
          )
        }
      </TabsetMaximizeButton>
    </>
  );
}

function PaneSeparator({ orientation }: { orientation: Orientation }) {
  const { t } = useTranslation();
  return (
    <Separator
      aria-label={t("desk.resizePanes")}
      className={separator(orientation)}
    />
  );
}

function Preview({ tab }: { tab: DeskTab }) {
  const { t } = useTranslation();
  return tab.title ?? t("desk.newTab");
}

const renderTab = (tab: DeskTab, props: TabRenderProps) => (
  <div {...props}>
    <TabLabel tab={tab} />
  </div>
);
const renderTabContent = (tab: DeskTab) => <DeskPane tab={tab} />;
const renderToolbar = ({ id }: Pane) => <Toolbar pane={id} />;
const renderSeparator = (orientation: Orientation) => (
  <PaneSeparator orientation={orientation} />
);
const renderPreview = (tab: DeskTab) => <Preview tab={tab} />;
const renderEmpty = () => <EmptyPane />;

const classNames = {
  header: "flex h-10 shrink-0 items-stretch border-b bg-secondary",
  tabList: "flex min-w-0 flex-1 overflow-x-auto [scrollbar-width:none]",
  tab: "group/tab flex w-64 min-w-24 shrink cursor-pointer items-center gap-2 border-t-2 border-r border-t-transparent px-3 text-sm text-muted-foreground select-none hover:text-foreground data-drop-after:border-r-2 data-drop-after:border-r-primary data-drop-before:border-l-2 data-drop-before:border-l-primary data-tab-dragging:opacity-50 data-tab-selected:border-t-muted-foreground data-tab-selected:bg-background data-tab-selected:text-foreground group-[.pane-active]/pane:data-tab-selected:border-t-primary group-[.pane-active]/pane:data-tab-selected:font-semibold",
  tabPanels: "min-h-0 flex-1",
  tabContent: "h-full",
  toolbar: "flex shrink-0 items-center px-1",
  dropIndicator:
    "z-20 border-2 border-primary bg-primary/10 transition-[inset] duration-150 motion-reduce:transition-none",
  dragPreview:
    "max-w-64 truncate border bg-popover px-3 py-1.5 text-sm font-semibold",
};

export function DeskWorkspace() {
  const { workspaceRef, defaultModel, onModelChanged, activate, announceMove } =
    useDeskWorkspace();
  useDeskRoute();
  const active = useDeskStore((state) => state.active);
  const names = useMemo(
    () => ({
      ...classNames,
      tabset: ({ id }: Pane) =>
        cn(
          "group/pane flex h-full flex-col bg-background",
          id === active && "pane-active",
        ),
    }),
    [active],
  );

  return (
    <Workspace<null>
      id="desk"
      className="h-full"
      workspaceRef={workspaceRef}
      defaultModel={defaultModel}
      onModelChanged={onModelChanged}
      onPointerDownCapture={activate}
      onFocusCapture={activate}
      hiddenTabBehavior="activity"
      lazyTabContent
      tabRemovalSelectionBehavior="recent"
      tabsetMinWidth="280px"
      tabsetMinHeight="160px"
      classNames={names}
      getKeyboardMoveAnnouncement={announceMove}
      renderTab={renderTab}
      renderDragPreview={renderPreview}
      renderTabContent={renderTabContent}
      renderTabsetToolbar={renderToolbar}
      renderEmptyTabset={renderEmpty}
      renderSeparator={renderSeparator}
    />
  );
}
