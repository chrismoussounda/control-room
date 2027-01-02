import { createFileRoute } from "@tanstack/react-router";
import { SubagentScreen } from "@/components/sessions/subagent-screen";

export const Route = createFileRoute("/machines/$machineId/subagents/$id")({
  component: SubagentPage,
});

function SubagentPage() {
  const { machineId, id } = Route.useParams();
  return (
    <SubagentScreen key={`${machineId}/${id}`} machineId={machineId} id={id} />
  );
}
