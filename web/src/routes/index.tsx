import { createFileRoute } from "@tanstack/react-router";
import { ApprovalList } from "@/components/approvals/approval-list";
import { BrowserPanel } from "@/components/browser/browser-panel";
import { SessionsView } from "@/components/sessions/sessions-view";
import { TerminalsPanel } from "@/components/terminals/terminals-panel";

export const Route = createFileRoute("/")({ component: HomePage });

function HomePage() {
  return (
    <div className="pb-10">
      <ApprovalList />
      <SessionsView />
      <TerminalsPanel />
      <BrowserPanel />
    </div>
  );
}
