import { useTranslation } from "react-i18next";
import { CopyPanel } from "@/components/layout/copy-button";

export function JobName({ what, short }: { what: string; short: string }) {
  const { t } = useTranslation();
  if (what === short) {
    return <p className="font-semibold break-words">{what}</p>;
  }
  return (
    <details>
      <summary className="min-h-11 cursor-pointer list-none [&::-webkit-details-marker]:hidden">
        <span className="line-clamp-2 font-semibold wrap-anywhere">
          {short}
        </span>
        <span className="text-muted-foreground underline underline-offset-4">
          {t("machines.jobs.whole")}
        </span>
      </summary>
      <CopyPanel text={what} tone="muted" className="my-1">
        <pre
          tabIndex={0}
          className="max-h-48 overflow-auto bg-muted p-3 pr-12 font-mono text-xs break-all whitespace-pre-wrap"
        >
          {what}
        </pre>
      </CopyPanel>
    </details>
  );
}
