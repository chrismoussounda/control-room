import { useState } from "react";
import { useTranslation } from "react-i18next";
import { CopyPanel } from "@/components/layout/copy-button";
import { SectionHeading } from "@/components/layout/section-heading";
import { terminal } from "@/components/sessions/styles";
import { useApprovalChecks, useCheckLog } from "@/hooks/use-approval-checks";
import { cn } from "@/lib/utils";

type Place = { machineId: string; id: string };

export function ApprovalChecks({ machineId, id }: Place) {
  const { t } = useTranslation();
  const { rows, failed } = useApprovalChecks(machineId, id);
  if (rows.length === 0 && !failed) return null;

  return (
    <section aria-labelledby="checks-title">
      <SectionHeading id="checks-title" title={t("approvals.verified.title")} />
      {failed && (
        <p role="alert" className="py-3 text-sm text-destructive">
          {t("approvals.verified.unread")}
        </p>
      )}
      <ul aria-labelledby="checks-title">
        {rows.map((row) => {
          const line = (
            <>
              <span className="font-semibold">{row.name}</span>{" "}
              <span className="text-sm text-muted-foreground">
                {row.detail}
              </span>{" "}
              <span
                className={cn(
                  "text-sm",
                  (row.state === "failed" || row.state === "cut") &&
                    "font-semibold text-destructive",
                )}
              >
                {t(`approvals.verified.${row.state}`)}
              </span>
            </>
          );
          return (
            <li key={row.key} className="border-b break-words">
              {row.logAt === undefined ? (
                <p className="py-3">{line}</p>
              ) : (
                <FailedCheck machineId={machineId} id={id} at={row.logAt}>
                  {line}
                </FailedCheck>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function FailedCheck({
  machineId,
  id,
  at,
  children,
}: Place & { at: number; children: React.ReactNode }) {
  const [open, setOpen] = useState(false);
  return (
    <details onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary className="min-h-11 cursor-pointer py-3">{children}</summary>
      {open && <CheckLog machineId={machineId} id={id} at={at} />}
    </details>
  );
}

function CheckLog({ machineId, id, at }: Place & { at: number }) {
  const { t } = useTranslation();
  const { log, failed } = useCheckLog(machineId, id, at);
  if (failed)
    return (
      <p role="alert" className="pb-3 text-sm text-destructive">
        {t("approvals.verified.noLog")}
      </p>
    );
  if (!log) return null;
  return (
    <div className="pb-3">
      {log.cut && (
        <p className="pb-2 text-sm text-muted-foreground">
          {t("approvals.verified.logCut")}
        </p>
      )}
      <CopyPanel text={log.text} cut={log.cut} tone="terminal">
        <pre className={terminal}>{log.text}</pre>
      </CopyPanel>
    </div>
  );
}
