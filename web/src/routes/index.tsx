import { createFileRoute } from "@tanstack/react-router";
import { SessionsView } from "@/components/sessions/sessions-view";
import { TerminalsPanel } from "@/components/terminals/terminals-panel";

export const Route = createFileRoute("/")({ component: HomePage });

function HomePage() {
  return (
    <div className="flex flex-col gap-10">
      <SessionsView />
      <TerminalsPanel />
    </div>
  );
}
