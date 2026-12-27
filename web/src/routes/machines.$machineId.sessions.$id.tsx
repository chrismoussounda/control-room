import { createFileRoute } from "@tanstack/react-router";
import { SessionScreen } from "@/components/sessions/session-screen";

export const Route = createFileRoute("/machines/$machineId/sessions/$id")({
  component: SessionPage,
});

function SessionPage() {
  const { machineId, id } = Route.useParams();
  return (
    <SessionScreen key={`${machineId}/${id}`} machineId={machineId} id={id} />
  );
}
