import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useCloseTerminal, useTerminals } from "@/hooks/use-terminals";

export function TerminalList() {
  const { t } = useTranslation();
  const terminals = useTerminals();
  const close = useCloseTerminal();

  if (!terminals.data?.length) return null;

  return (
    <ul aria-label={t("terminals.title")}>
      {terminals.data.map((terminal) => (
        <li
          key={terminal.id}
          className="flex flex-wrap items-baseline gap-x-4 border-b"
        >
          <Link
            to="/terminals/$id"
            params={{ id: terminal.id }}
            className="min-w-0 flex-1 py-3 font-semibold break-words underline-offset-4 hover:underline"
          >
            {terminal.title}
          </Link>
          {terminal.exited && (
            <span className="text-sm text-muted-foreground">
              {t("terminals.exited", { code: terminal.exitCode })}
            </span>
          )}
          <button
            type="button"
            className="min-h-11 text-sm text-muted-foreground underline underline-offset-4 hover:text-foreground"
            onClick={() => close.mutate(terminal.id)}
          >
            {t("terminals.close")}
          </button>
        </li>
      ))}
    </ul>
  );
}
