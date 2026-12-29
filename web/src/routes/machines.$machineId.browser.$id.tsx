import { createFileRoute } from "@tanstack/react-router";
import { BrowserScreen } from "@/components/browser/browser-screen";

export const Route = createFileRoute("/machines/$machineId/browser/$id")({
  component: BrowserPage,
});

function BrowserPage() {
  const { machineId, id } = Route.useParams();
  return (
    <BrowserScreen key={`${machineId}/${id}`} machineId={machineId} id={id} />
  );
}
