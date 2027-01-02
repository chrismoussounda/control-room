import { BrowserScreen } from "@/components/browser/browser-screen";
import { SessionScreen } from "@/components/sessions/session-screen";
import { TerminalScreen } from "@/components/terminals/terminal-screen";
import { useDeskPane } from "@/hooks/use-desk-pane";
import { type DeskTab, placeOf } from "@/lib/desk-tabs";
import { PaneFrame } from "./pane-frame";
import { StartPane } from "./start-pane";

function Screen({ tab }: { tab: DeskTab }) {
  const place = placeOf(tab.id);
  switch (place?.kind) {
    case "sessions":
      return <SessionScreen machineId={place.machineId} id={place.id} />;
    case "terminals":
      return <TerminalScreen machineId={place.machineId} id={place.id} />;
    case "browser":
      return <BrowserScreen machineId={place.machineId} id={place.id} />;
    default:
      return <StartPane />;
  }
}

export function DeskPane({ tab }: { tab: DeskTab }) {
  const pane = useDeskPane(tab.id);
  return (
    <PaneFrame title={tab.title} {...pane}>
      <Screen tab={tab} />
    </PaneFrame>
  );
}

export function EmptyPane() {
  const pane = useDeskPane();
  return (
    <PaneFrame {...pane}>
      <StartPane />
    </PaneFrame>
  );
}
