import { createFileRoute } from "@tanstack/react-router";
import { ChangesScreen } from "@/components/changes/changes-screen";

export const Route = createFileRoute("/machines/$machineId/changes/$name")({
  component: ChangesPage,
});

function ChangesPage() {
  const { machineId, name } = Route.useParams();
  return <ChangesScreen machine={machineId} project={name} />;
}
