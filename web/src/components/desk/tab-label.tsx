import { Globe, Plus, SquareTerminal, X } from "lucide-react";
import { type ReactNode, useEffect } from "react";
import { useTranslation } from "react-i18next";
import { TabCloseButton, useParentWorkspace } from "react-resizable-panels";
import { SessionMark } from "@/components/sessions/session-mark";
import { useBrowserSpace, useSpaceLabel } from "@/hooks/use-browser-spaces";
import { useSession } from "@/hooks/use-session";
import { useTerminal } from "@/hooks/use-terminals";
import { type DeskTab, type Place, placeOf } from "@/lib/desk-tabs";
import { folderName } from "@/lib/format";
import { groupOf } from "@/lib/session-order";

type Target = Exclude<Place, { kind: "start" }>;

function Label({
  tab,
  mark,
  name,
  otherwise,
}: {
  tab: DeskTab;
  mark?: ReactNode;
  name?: string;
  otherwise: string;
}) {
  const { t } = useTranslation();
  const workspace = useParentWorkspace();
  const { id, title } = tab;

  // What is closed on its machine keeps the last name it had.
  useEffect(() => {
    if (name && name !== title) workspace?.updateTab(id, { title: name });
  }, [workspace, id, title, name]);

  const shown = name || title || otherwise;
  return (
    <>
      {mark}
      <span className="min-w-0 flex-1 truncate" title={shown}>
        {shown}
      </span>
      <TabCloseButton
        data-closes-tab
        // Safari would give the focus to the tab around it.
        onMouseDown={(event) => event.preventDefault()}
        aria-label={t("desk.closeTab", { name: shown })}
        className="-mr-1.5 flex size-6 shrink-0 items-center justify-center text-muted-foreground not-pointer-coarse:pointer-events-none not-pointer-coarse:opacity-0 group-hover/tab:pointer-events-auto group-hover/tab:opacity-100 group-data-tab-selected/tab:pointer-events-auto group-data-tab-selected/tab:opacity-100 hover:text-foreground"
      >
        <X aria-hidden className="size-3.5" />
      </TabCloseButton>
    </>
  );
}

function SessionLabel({ tab, at }: { tab: DeskTab; at: Target }) {
  const { t } = useTranslation();
  const { session } = useSession(at.machineId, at.id);
  return (
    <Label
      tab={tab}
      mark={session && <SessionMark group={groupOf(session.status)} />}
      name={session && (session.name || folderName(session.cwd))}
      otherwise={t("conversation.one")}
    />
  );
}

function TerminalLabel({ tab, at }: { tab: DeskTab; at: Target }) {
  const { t } = useTranslation();
  const { terminal } = useTerminal(at.machineId, at.id);
  return (
    <Label
      tab={tab}
      mark={<SquareTerminal aria-hidden className="size-3.5 shrink-0" />}
      name={terminal?.title}
      otherwise={t("terminals.one")}
    />
  );
}

function BrowserLabel({ tab, at }: { tab: DeskTab; at: Target }) {
  const { t } = useTranslation();
  const space = useBrowserSpace(at.machineId, at.id, { watched: false });
  const label = useSpaceLabel();
  return (
    <Label
      tab={tab}
      mark={<Globe aria-hidden className="size-3.5 shrink-0" />}
      name={space && label(space).title}
      otherwise={t("browser.one")}
    />
  );
}

const labels = {
  sessions: SessionLabel,
  terminals: TerminalLabel,
  browser: BrowserLabel,
};

export function TabLabel({ tab }: { tab: DeskTab }) {
  const { t } = useTranslation();
  const place = placeOf(tab.id);
  if (!place || place.kind === "start")
    return (
      <Label
        tab={tab}
        mark={<Plus aria-hidden className="size-3.5 shrink-0" />}
        otherwise={t("desk.newTab")}
      />
    );
  const KindLabel = labels[place.kind];
  return <KindLabel tab={tab} at={place} />;
}
