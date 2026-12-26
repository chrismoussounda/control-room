import { Outlet, createRootRoute } from "@tanstack/react-router";
import { useSessionsStream } from "@/hooks/use-sessions";
import { AppHeader } from "@/components/layout/app-header";

export const Route = createRootRoute({ component: RootLayout });

function RootLayout() {
  useSessionsStream();
  return (
    <div className="min-h-svh bg-background text-base text-foreground">
      <AppHeader />
      <main className="mx-auto max-w-6xl px-4 pb-10 md:px-7">
        <Outlet />
      </main>
    </div>
  );
}
