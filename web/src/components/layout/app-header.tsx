import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { AppControls, control } from "@/components/layout/app-controls";
import { Mark } from "@/components/layout/mark";
import { MachinePicker } from "@/components/machines/machine-picker";
import { useSignedIn } from "@/hooks/use-auth";
import { useHubStatus } from "@/hooks/use-hub-status";
import { usePageFrame } from "@/hooks/use-page-frame";
import { cn } from "@/lib/utils";

const tab = cn(
  control,
  "inline-flex items-center aria-[current=page]:font-semibold aria-[current=page]:text-foreground",
);

export function AppHeader() {
  const { t } = useTranslation();
  const status = useHubStatus();
  const signedIn = useSignedIn();
  const { phone, picker, onDesk } = usePageFrame();
  const showStatus =
    signedIn && status !== "unknown" && !(phone && status === "connected");

  const links = signedIn && (
    <>
      <Link to="/projects" activeOptions={{ exact: true }} className={tab}>
        {t("projects.title")}
      </Link>
      <Link to="/machines" activeOptions={{ exact: true }} className={tab}>
        {t("machines.title")}
      </Link>
    </>
  );

  return (
    <header className="border-b-2 border-rule">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 px-4 py-2 md:px-7 lg:max-w-none lg:px-4">
        <Link
          to="/"
          // The desk answers with the tab in use: no second step in the history for it.
          replace={onDesk}
          className="flex items-center gap-x-4"
        >
          <Mark />
          <span className="font-heading text-2xl font-semibold tracking-tight">
            {t("app.name")}
          </span>
        </Link>
        <div className="ml-auto flex items-center gap-x-4">
          {signedIn && !phone && <MachinePicker />}
          {showStatus && (
            <span
              className={cn(
                "text-sm",
                status === "connected"
                  ? "text-muted-foreground"
                  : "font-semibold text-destructive",
              )}
            >
              {t(`app.${status}`)}
            </span>
          )}
          {phone ? links : <AppControls>{links}</AppControls>}
        </div>
        {signedIn && phone && picker && (
          <div className="basis-full">
            <MachinePicker />
          </div>
        )}
      </div>
    </header>
  );
}
