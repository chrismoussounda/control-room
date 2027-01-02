import { Link, useLocation } from "@tanstack/react-router";
import { Columns2 } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useDeskActions } from "@/hooks/use-desk";
import { linkTo, type PaneKind, tabId } from "@/lib/desk-tabs";
import { cn } from "@/lib/utils";

export function ColumnRow({
  kind,
  machineId,
  id,
  name,
  mark,
  aside,
  visible,
  nested = false,
  children,
}: {
  kind: PaneKind;
  machineId: string;
  id: string;
  name: string;
  mark?: ReactNode;
  aside?: ReactNode;
  visible: Set<string>;
  nested?: boolean;
  children?: ReactNode;
}) {
  const { t } = useTranslation();
  const { openBeside } = useDeskActions();
  // The home address holds no tab to go back to.
  const atHome = useLocation({ select: ({ pathname }) => pathname === "/" });
  const tab = tabId(kind, machineId, id);
  const beside = () => openBeside(kind, machineId, id, name);

  return (
    <li className="group/row relative">
      <Link
        {...linkTo(tab)}
        replace={atHome}
        className={cn(
          "grid grid-cols-[0.5rem_minmax(0,1fr)_auto] items-baseline gap-x-2.5 border-l-2 border-transparent py-2 pr-3 pl-2.5 hover:bg-muted aria-[current=page]:border-primary aria-[current=page]:bg-muted",
          nested && "py-1 pl-7",
          visible.has(tab) && "border-border",
        )}
        onClick={(event) => {
          if (!event.altKey) return;
          event.preventDefault();
          beside();
        }}
      >
        {mark ?? <span aria-hidden />}
        <span
          className={cn("truncate text-sm", !nested && "font-semibold")}
          title={name}
        >
          {name}
        </span>
        <span className="text-xs whitespace-nowrap text-muted-foreground not-pointer-coarse:group-focus-within/row:invisible not-pointer-coarse:group-hover/row:invisible pointer-coarse:pr-6">
          {aside}
        </span>
        {children && (
          <span className="col-span-2 col-start-2 min-w-0 text-xs text-muted-foreground">
            {children}
          </span>
        )}
      </Link>
      <button
        type="button"
        aria-label={t("desk.beside", { name })}
        title={t("desk.besideHint")}
        className="absolute top-1 right-1.5 flex size-7 items-center justify-center text-muted-foreground not-pointer-coarse:opacity-0 group-focus-within/row:opacity-100 group-hover/row:opacity-100 hover:text-foreground"
        onClick={beside}
      >
        <Columns2 aria-hidden className="size-4" />
      </button>
    </li>
  );
}
