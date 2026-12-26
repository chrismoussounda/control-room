import { Outlet, createRootRoute } from "@tanstack/react-router";
import { useSessionsStream } from "@/hooks/use-sessions";
import { useTabTitle } from "@/hooks/use-tab-title";
import { AppHeader } from "@/components/layout/app-header";

export const Route = createRootRoute({ component: RootLayout });

function RootLayout() {
  useSessionsStream();
  useTabTitle();
  return (
    <div className="flex min-h-svh flex-col bg-background text-base text-foreground">
      <AppHeader />
      <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col px-4 md:px-7">
        <Outlet />
      </main>
    </div>
  );
}
