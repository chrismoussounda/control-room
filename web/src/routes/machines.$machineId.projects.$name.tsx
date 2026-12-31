import { createFileRoute } from "@tanstack/react-router";
import { ProjectScreen } from "@/components/projects/project-screen";

export const Route = createFileRoute("/machines/$machineId/projects/$name")({
  component: ProjectPage,
});

function ProjectPage() {
  const { machineId, name } = Route.useParams();
  return (
    <ProjectScreen
      key={`${machineId}/${name}`}
      machineId={machineId}
      name={name}
    />
  );
}
