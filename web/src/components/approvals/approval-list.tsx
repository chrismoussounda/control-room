import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { useApprovals } from "@/hooks/use-approvals";

export function ApprovalList() {
  const { t } = useTranslation();
  const approvals = useApprovals();
  if (approvals.length === 0) return null;

  return (
    <section aria-labelledby="approvals-title">
      <SectionHeading id="approvals-title" title={t("approvals.title")} />
      <ul aria-labelledby="approvals-title">
        {approvals.map((approval) => (
          <li key={approval.id} className="border-b">
            <Link
              to="/machines/$machineId/approvals/$id"
              params={approval.params}
              className="grid min-h-11 grid-cols-[minmax(0,1fr)_auto] gap-x-4 py-3 hover:bg-muted"
            >
              <span className="font-semibold break-words">
                <span className="text-primary">
                  {t(`approvals.actions.${approval.action}`)}
                </span>{" "}
                {approval.title}
              </span>
              <span className="text-sm text-muted-foreground">
                {approval.since}
              </span>
              <span className="col-span-2 text-sm break-words text-muted-foreground">
                {approval.place}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
