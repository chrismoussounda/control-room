import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { PageHead } from "@/components/layout/page-head";
import { Skeleton } from "@/components/ui/skeleton";
import { useApproval } from "@/hooks/use-approval";
import { ApprovalChecks } from "./approval-checks";
import { ApprovalCommand } from "./approval-command";
import { DiffFile } from "./diff-file";

const wordLimit = 300;

export function ApprovalScreen({
  machineId,
  id,
}: {
  machineId: string;
  id: string;
}) {
  const { t } = useTranslation();
  const {
    approval,
    files,
    isPending,
    failure,
    word,
    setWord,
    armed,
    disabled,
    given,
    sayYes,
    sayNo,
  } = useApproval(machineId, id);
  const admin = approval?.action === "admin";
  const command = admin || approval?.action === "action";
  const over =
    given ||
    failure === "gone" ||
    failure === "changed" ||
    failure === "answered";

  return (
    <div className="pb-10">
      <PageHead
        title={
          approval && (
            <>
              <span className="text-primary">
                {t(`approvals.actions.${approval.action}`)}
              </span>{" "}
              {approval.title}
            </>
          )
        }
      />
      {isPending && (
        <div role="status" aria-label={t("approvals.loading")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {approval && (
        <>
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 border-b py-4 text-sm">
            <dt className="text-muted-foreground">{t("approvals.project")}</dt>
            <dd>{approval.project}</dd>
            {command && approval.folder && (
              <>
                <dt className="text-muted-foreground">
                  {t("approvals.folder")}
                </dt>
                <dd className="font-mono break-all">{approval.folder}</dd>
              </>
            )}
            {!command && (
              <>
                <dt className="text-muted-foreground">
                  {t("approvals.branch")}
                </dt>
                <dd className="font-mono break-all">
                  {approval.branch}{" "}
                  <span className="whitespace-nowrap">
                    ({approval.commit.slice(0, 10)})
                  </span>
                </dd>
                <dt className="text-muted-foreground">{t("approvals.base")}</dt>
                <dd className="font-mono break-all">{approval.base}</dd>
              </>
            )}
            {approval.checks && (
              <>
                <dt className="col-span-2 pt-2 text-muted-foreground">
                  {t("approvals.checks")}
                </dt>
                <dd className="col-span-2 break-words whitespace-pre-wrap">
                  {approval.checks}
                </dd>
              </>
            )}
          </dl>
          {command ? (
            <ApprovalCommand
              command={approval.command}
              reason={approval.body}
              hint={t(admin ? "approvals.admin.hint" : "approvals.action.hint")}
            />
          ) : (
            <ApprovalChecks machineId={machineId} id={id} />
          )}
        </>
      )}
      {failure && (
        <p role="alert" className="py-4 font-semibold text-destructive">
          {t(`approvals.failure.${failure}`)}
        </p>
      )}
      {given && (
        <p role="status" className="py-4 font-semibold">
          {t(
            command && given === "yes"
              ? `approvals.${admin ? "admin" : "action"}.given`
              : `approvals.given.${given}`,
          )}
        </p>
      )}
      {approval && !over && (
        <div className="border-b py-4">
          {approval.replaces > 0 && (
            <p className="pb-3 font-semibold text-destructive">
              {t("approvals.replaces", { count: approval.replaces })}
            </p>
          )}
          {approval.diff.cut && (
            <p className="pb-3 font-semibold text-destructive">
              {t("approvals.cut", {
                shown: files.length,
                total: approval.fileCount,
              })}
            </p>
          )}
          <label className="block text-sm">
            <span className="text-muted-foreground">{t("approvals.word")}</span>
            <textarea
              className="mt-1 block w-full border bg-background p-2 text-base"
              rows={2}
              maxLength={wordLimit}
              value={word}
              onChange={(event) => setWord(event.target.value)}
            />
          </label>
          <div className="mt-3 flex flex-wrap gap-3">
            <Button
              className="h-11 px-6 text-base"
              disabled={disabled}
              onClick={sayYes}
            >
              {t(
                approval.passkey
                  ? "approvals.yesPasskey"
                  : armed
                    ? `approvals.confirm.${approval.action}`
                    : admin
                      ? "approvals.admin.done"
                      : "approvals.yes",
              )}
            </Button>
            <Button
              variant="outline"
              className="h-11 px-6 text-base"
              disabled={disabled}
              onClick={sayNo}
            >
              {t("approvals.no")}
            </Button>
          </div>
        </div>
      )}
      {approval?.body && !command && (
        <section aria-labelledby="body-title">
          <SectionHeading id="body-title" title={t("approvals.body")} />
          <div className="border-b py-4">
            <MessageMarkdown text={approval.body} />
          </div>
        </section>
      )}
      {approval && !command && (
        <section aria-labelledby="commits-title">
          <SectionHeading
            id="commits-title"
            title={t("approvals.commits", { count: approval.commitCount })}
          />
          <ul aria-labelledby="commits-title">
            {approval.commits.map((commit) => (
              <li key={commit.hash} className="border-b py-2 break-words">
                <span className="mr-3 font-mono text-sm text-muted-foreground">
                  {commit.hash}
                </span>
                {commit.subject}
              </li>
            ))}
          </ul>
          {approval.commits.length < approval.commitCount && (
            <p className="py-3 text-sm text-destructive">
              {t("approvals.commitsCut", { count: approval.commits.length })}
            </p>
          )}
        </section>
      )}
      {approval && !command && (
        <section aria-labelledby="files-title">
          <SectionHeading
            id="files-title"
            title={t("approvals.files", { count: approval.fileCount })}
          />
          {files.map((file, index) => (
            <DiffFile
              key={`${index} ${file.name}`}
              file={file}
              startsOpen={files.length === 1}
            />
          ))}
        </section>
      )}
    </div>
  );
}
