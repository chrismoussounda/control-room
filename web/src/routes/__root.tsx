import { Outlet, createRootRoute } from "@tanstack/react-router";
import { useSessionsStream } from "@/hooks/use-sessions";
import { AppHeader } from "@/components/layout/app-header";

export const Route = createRootRoute({ component: RootLayout });

function RootLayout() {
  useSessionsStream();
  return (
    <div className="min-h-svh bg-background text-base text-foreground">
      <AppHeader />
      <main className="p-4 md:p-6">
        <Outlet />
      </main>
    </div>
  );
}
