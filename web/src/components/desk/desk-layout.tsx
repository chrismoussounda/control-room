import { useMatches } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
  Group,
  Panel,
  Separator,
  useDefaultLayout,
} from "react-resizable-panels";
import { deskMainId } from "@/hooks/use-desk";
import { isDeskPath } from "@/lib/desk-tabs";
import { DeskColumn } from "./desk-column";
import { DeskWorkspace } from "./desk-workspace";
import { separator } from "./styles";

export function DeskLayout({
  notices,
  children,
}: {
  notices: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  // What the outlet shows, which follows the address a moment later; the root alone is a page not found.
  const path = useMatches({
    select: (matches) =>
      matches.length > 1 ? matches[matches.length - 1].pathname : undefined,
  });
  const widths = useDefaultLayout({
    id: "regie.column",
    storage: localStorage,
  });

  return (
    <Group {...widths} className="min-h-0 flex-1">
      <Panel
        id="desk-column"
        defaultSize="300px"
        minSize="220px"
        maxSize="480px"
        groupResizeBehavior="preserve-pixel-size"
      >
        <DeskColumn />
      </Panel>
      <Separator
        aria-label={t("desk.resizeColumn")}
        className={separator("horizontal")}
      />
      <Panel id={deskMainId}>
        <main className="flex h-full flex-col">
          <div className="px-4">{notices}</div>
          <div className="min-h-0 flex-1">
            {path !== undefined && isDeskPath(path) ? (
              <DeskWorkspace />
            ) : (
              <div
                key={path}
                className="@container/page h-full overflow-y-auto"
              >
                <div className="flex min-h-full w-full flex-col px-4 @3xl/page:px-7">
                  {children}
                </div>
              </div>
            )}
          </div>
        </main>
      </Panel>
    </Group>
  );
}
