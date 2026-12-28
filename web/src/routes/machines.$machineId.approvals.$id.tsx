import { createFileRoute } from "@tanstack/react-router";
import { ApprovalScreen } from "@/components/approvals/approval-screen";

export const Route = createFileRoute("/machines/$machineId/approvals/$id")({
  component: ApprovalPage,
});

function ApprovalPage() {
  const { machineId, id } = Route.useParams();
  return (
    <ApprovalScreen key={`${machineId}/${id}`} machineId={machineId} id={id} />
  );
}
