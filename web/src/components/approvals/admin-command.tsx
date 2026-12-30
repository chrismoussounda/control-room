import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { useCopy } from "@/hooks/use-copy";

export function AdminCommand({
  command,
  reason,
}: {
  command: string;
  reason: string;
}) {
  const { t } = useTranslation();
  const { state, copy } = useCopy();

  return (
    <>
      {reason && (
        <section aria-labelledby="reason-title">
          <SectionHeading
            id="reason-title"
            title={t("approvals.admin.reason")}
          />
          <div className="border-b py-4">
            <MessageMarkdown text={reason} />
          </div>
        </section>
      )}
      <section aria-labelledby="command-title">
        <SectionHeading
          id="command-title"
          title={t("approvals.admin.command")}
        />
        <div className="border-b py-4">
          <p className="pb-3 text-sm text-muted-foreground">
            {t("approvals.admin.hint")}
          </p>
          <pre className="border bg-muted p-3 font-mono text-sm break-all whitespace-pre-wrap">
            {command}
          </pre>
          <div className="mt-3 flex flex-wrap items-center gap-3">
            <Button
              variant="outline"
              className="h-11 px-6 text-base"
              onClick={() => copy(command)}
            >
              {t("approvals.admin.copy")}
            </Button>
            {state && (
              <span role="status" className="text-sm">
                {t(`approvals.admin.${state}`)}
              </span>
            )}
          </div>
        </div>
      </section>
    </>
  );
}
