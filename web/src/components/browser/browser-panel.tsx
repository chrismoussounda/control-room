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
              className="flex flex-wrap items-baseline gap-x-4 border-b"
            >
              <Link
                to="/machines/$machineId/browser/$id"
                params={{ machineId: space.machine.id, id: space.id }}
                className="min-w-0 flex-1 basis-48 py-3 font-semibold break-words underline-offset-4 hover:underline"
              >
                {title}
              </Link>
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
            </li>
          );
        })}
      </ul>
    </section>
  );
}
