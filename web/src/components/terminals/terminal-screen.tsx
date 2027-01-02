import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { useConfirmClose } from "@/hooks/use-confirm-close";
import { useTerminalStream } from "@/hooks/use-terminal-stream";
import { useTerminalSession } from "@/hooks/use-terminal-session";
import { useTerminal } from "@/hooks/use-terminals";
import { useWaitingTerminal } from "@/hooks/use-waiting-terminal";
import { cn } from "@/lib/utils";
import { QuickReplies } from "./quick-replies";
import { TerminalKeyBar } from "./terminal-key-bar";

const control = "min-h-11 text-sm underline underline-offset-4";

export function TerminalScreen({
  machineId,
  id,
}: {
  machineId: string;
  id: string;
}) {
  const { t } = useTranslation();
  const { terminal, missing } = useTerminal(machineId, id);
  const { containerRef, state, exitCode, takesKeys, press, ctrl, toggleCtrl } =
    useTerminalStream(machineId, id);
  const waiting = useWaitingTerminal(machineId, id);
  const closing = useConfirmClose(machineId, id);
  const session = useTerminalSession(machineId, id);

  return (
    <section className="flex flex-1 flex-col">
      <PageHead
        back={t("terminals.back")}
        oneLine
        sticky={false}
        title={terminal?.title ?? t("terminals.one")}
        note={
          <p role="status" className="truncate text-sm text-muted-foreground">
            {missing || state === "gone"
              ? t("terminals.missing")
              : state === "exited"
                ? t("terminals.exited", { code: exitCode ?? 0 })
                : t(`terminals.state.${state}`)}
          </p>
        }
      >
        {session && (
          <Link
            to="/machines/$machineId/sessions/$id"
            params={{ machineId, id: session }}
            className={cn(control, "py-3 font-semibold")}
          >
            {t("conversation.title")}
          </Link>
        )}
        {terminal && (
          <button
            type="button"
            className={cn(
              control,
              closing.armed
                ? "font-semibold text-destructive"
                : "text-muted-foreground",
            )}
            disabled={closing.isPending}
            onClick={closing.press}
          >
            {closing.armed ? t("terminals.confirmClose") : t("terminals.close")}
          </button>
        )}
      </PageHead>
      <div className="relative -mx-4 min-h-64 flex-1 bg-terminal md:mx-0 md:my-3">
        <div
          ref={containerRef}
          aria-label={t("terminals.one")}
          className="absolute inset-2 overflow-hidden"
        />
      </div>
      {waiting !== undefined && (
        <QuickReplies key={waiting} press={press} disabled={!takesKeys} />
      )}
      <TerminalKeyBar
        press={press}
        ctrl={ctrl}
        toggleCtrl={toggleCtrl}
        disabled={!takesKeys}
      />
    </section>
  );
}
