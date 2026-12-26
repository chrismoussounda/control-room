import { createFileRoute } from "@tanstack/react-router";
import { TerminalScreen } from "@/components/terminals/terminal-screen";

export const Route = createFileRoute("/terminals/$id")({
  component: TerminalPage,
});

function TerminalPage() {
  const { id } = Route.useParams();
  return <TerminalScreen key={id} id={id} />;
}
