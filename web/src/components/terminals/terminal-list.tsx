import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useCloseTerminal, useTerminals } from "@/hooks/use-terminals";

export function TerminalList() {
  const { t } = useTranslation();
  const terminals = useTerminals();
  const close = useCloseTerminal();

  if (!terminals.data?.length) return null;

  return (
    <ul aria-label={t("terminals.title")} className="flex flex-col gap-2">
      {terminals.data.map((terminal) => (
        <li
          key={terminal.id}
          className="flex items-center gap-3 rounded-lg border p-3"
        >
          <Link
            to="/terminals/$id"
            params={{ id: terminal.id }}
            className="flex-1 py-2 text-base font-medium underline-offset-4 hover:underline"
          >
            {terminal.title}
          </Link>
          {terminal.exited && (
            <span className="text-sm text-muted-foreground">
              {t("terminals.exited", { code: terminal.exitCode })}
            </span>
          )}
          <Button
            variant="outline"
            className="h-11 px-4 text-base"
            onClick={() => close.mutate(terminal.id)}
          >
            {t("terminals.close")}
          </Button>
        </li>
      ))}
    </ul>
  );
}
