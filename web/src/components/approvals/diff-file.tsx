import { useState } from "react";
import { useTranslation } from "react-i18next";
import { DiffLines } from "@/components/sessions/diff-lines";
import type { DiffFile as File } from "@/lib/git-diff";

export function DiffFile({
  file,
  startsOpen,
}: {
  file: File;
  startsOpen: boolean;
}) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(startsOpen);

  return (
    <details
      open={open}
      onToggle={(event) => setOpen(event.currentTarget.open)}
      className="border-b"
    >
      <summary className="min-h-11 cursor-pointer py-3 font-mono text-sm break-all">
        {file.name}{" "}
        <span className="text-muted-foreground">
          +{file.added} -{file.removed}
        </span>
      </summary>
      {open && file.notes.length > 0 && (
        <p className="pb-3 font-mono text-xs break-all whitespace-pre-wrap text-muted-foreground">
          {file.notes.join("\n")}
        </p>
      )}
      {open &&
        (file.lines.length > 0 ? (
          <div className="pb-3 font-mono text-xs">
            <DiffLines lines={file.lines} />
          </div>
        ) : (
          <p className="pb-3 text-sm text-muted-foreground">
            {t("approvals.noLines")}
          </p>
        ))}
    </details>
  );
}
