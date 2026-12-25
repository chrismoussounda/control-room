import { createFileRoute } from "@tanstack/react-router";
import { SessionsView } from "@/components/sessions/sessions-view";

export const Route = createFileRoute("/")({ component: SessionsView });
