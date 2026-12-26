import { createFileRoute } from "@tanstack/react-router";
import { MachinesScreen } from "@/components/machines/machines-screen";

export const Route = createFileRoute("/machines/")({
  component: MachinesScreen,
});
