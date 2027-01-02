import { Outlet, createRootRoute } from "@tanstack/react-router";
import { lazy, Suspense } from "react";
import { AppFooter } from "@/components/layout/app-footer";
import { AppHeader } from "@/components/layout/app-header";
import { HubUnreachable } from "@/components/layout/hub-unreachable";
import { NewVersion } from "@/components/layout/new-version";
import { NotFound } from "@/components/layout/not-found";
import { useAuthGate } from "@/hooks/use-auth";
import { useTrail } from "@/hooks/use-back";
import { useChannel } from "@/hooks/use-channel";
import { useDeviceNotified } from "@/hooks/use-notifications";
import { useDeskLayout } from "@/hooks/use-phone-layout";
import { useTabTitle } from "@/hooks/use-tab-title";

// Only a wide window pays for the panes.
const DeskLayout = lazy(() =>
  import("@/components/desk/desk-layout").then((desk) => ({
    default: desk.DeskLayout,
  })),
);

export const Route = createRootRoute({
  component: RootLayout,
  notFoundComponent: NotFound,
});

function RootLayout() {
  const gate = useAuthGate();
  useChannel(gate.signedIn);
  useDeviceNotified(gate.signedIn);
  useTabTitle();
  useTrail();
  const wide = useDeskLayout();
  const notices = (
    <>
      {gate.unreachable && <HubUnreachable retry={gate.retry} />}
      {gate.signedIn && <NewVersion />}
    </>
  );

  if (wide && gate.signedIn && gate.showPage)
    return (
      <div className="flex h-svh flex-col bg-background text-base text-foreground">
        <AppHeader />
        <Suspense>
          <DeskLayout notices={notices}>
            <Outlet />
          </DeskLayout>
        </Suspense>
      </div>
    );

  return (
    <div className="flex min-h-svh flex-col bg-background text-base text-foreground">
      <AppHeader />
      <main className="@container/page flex flex-1 flex-col">
        <div className="mx-auto flex w-full max-w-6xl flex-1 flex-col px-4 @3xl/page:px-7">
          {notices}
          {gate.showPage && <Outlet />}
        </div>
      </main>
      <AppFooter />
    </div>
  );
}
