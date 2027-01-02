import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { useBrowserSpaces, useSpaceLabel } from "@/hooks/use-browser-spaces";
import { useMachineScope } from "@/hooks/use-machines";

export function BrowserPanel() {
  const { t } = useTranslation();
  const spaces = useBrowserSpaces();
  const { several } = useMachineScope();
  const label = useSpaceLabel();

  if (spaces.length === 0) return null;

  return (
    <section aria-labelledby="browser-title">
      <SectionHeading
        id="browser-title"
        title={t("browser.title")}
        count={spaces.length}
      />
      <ul aria-labelledby="browser-title">
        {spaces.map((space) => {
          const { title, site } = label(space);
          return (
            <li
              key={`${space.machine.id}/${space.id}`}
              className="border-b pb-3 @3xl/page:flex @3xl/page:items-baseline @3xl/page:gap-x-4 @3xl/page:pb-0"
            >
              <Link
                to="/machines/$machineId/browser/$id"
                params={{ machineId: space.machine.id, id: space.id }}
                className="block pt-3 pb-1 font-semibold break-words underline-offset-4 hover:underline @3xl/page:min-w-0 @3xl/page:flex-1 @3xl/page:pb-3"
              >
                {title}
              </Link>
              <p className="flex min-w-0 flex-wrap gap-x-4 text-sm">
                <span className="max-w-full min-w-0 truncate font-mono text-sm text-muted-foreground">
                  {site}
                </span>
                {several && (
                  <span className="text-sm text-muted-foreground">
                    {space.machine.name}
                  </span>
                )}
                {space.yours && (
                  <strong className="text-sm font-semibold text-primary">
                    {t("browser.yours")}
                  </strong>
                )}
              </p>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
