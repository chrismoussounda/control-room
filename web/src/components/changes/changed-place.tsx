import { useState } from "react";
import { useTranslation } from "react-i18next";
import { DiffFile } from "@/components/approvals/diff-file";
import { Skeleton } from "@/components/ui/skeleton";
import { useChangesDiff } from "@/hooks/use-changes";
import type { ChangedPlace as Place } from "@/lib/change-schema";
import { folderName } from "@/lib/format";

export function ChangedPlace({
  machine,
  project,
  place,
  startsOpen,
}: {
  machine: string;
  project: string;
  place: Place;
  startsOpen: boolean;
}) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(startsOpen);
  const { files, hidden, cut, isPending, isError } = useChangesDiff(
    { machine, project, at: place.folder },
    open && !place.unread,
  );
  const name = (
    <>
      <span className="font-mono text-sm break-all">
        {place.branch || t("projects.noBranch")}
      </span>
      <span className="block text-sm break-all text-muted-foreground">
        {folderName(place.folder)} ·{" "}
        <span className="inline-block break-normal">
          {place.unread
            ? t("changes.unread")
            : t("changes.files", { count: place.files })}
        </span>
      </span>
    </>
  );

  if (place.unread) return <li className="border-b py-3">{name}</li>;

  return (
    <li className="border-b border-rule">
      <details
        open={open}
        onToggle={(event) => setOpen(event.currentTarget.open)}
      >
        <summary className="min-h-12 cursor-pointer py-3">
          <span className="inline-block w-[calc(100%-1.5rem)] align-top">
            {name}
          </span>
        </summary>
        {open && (
          <div className="border-t pl-3">
            {isPending && !isError && (
              <div
                role="status"
                aria-label={t("changes.loading")}
                className="py-4"
              >
                <Skeleton className="h-12 w-full rounded-none" />
              </div>
            )}
            {isError && (
              <p role="alert" className="py-4 font-semibold text-destructive">
                {t("changes.diffFailed")}
              </p>
            )}
            {files.map((file) => (
              <DiffFile
                key={file.name}
                file={file}
                startsOpen={files.length === 1}
              />
            ))}
            {cut && (
              <p className="py-3 text-sm text-muted-foreground">
                {t("changes.cut")}
              </p>
            )}
            {hidden > 0 && (
              <p className="py-3 text-sm text-muted-foreground">
                {t("changes.hidden", { count: hidden })}
              </p>
            )}
          </div>
        )}
      </details>
    </li>
  );
}
