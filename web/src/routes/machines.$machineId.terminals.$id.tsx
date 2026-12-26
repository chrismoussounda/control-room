import { createFileRoute } from "@tanstack/react-router";
import { TerminalScreen } from "@/components/terminals/terminal-screen";

export const Route = createFileRoute("/machines/$machineId/terminals/$id")({
  component: TerminalPage,
});

function TerminalPage() {
  const { machineId, id } = Route.useParams();
  return (
    <TerminalScreen key={`${machineId}/${id}`} machineId={machineId} id={id} />
  );
}
