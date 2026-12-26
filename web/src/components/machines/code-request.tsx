import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";

export function CodeRequest({
  label,
  hint,
  ask,
  isPending,
  failed,
  code,
  validUntil,
  children,
}: {
  label: string;
  hint: string;
  ask: () => void;
  isPending: boolean;
  failed: boolean;
  code?: string;
  validUntil?: string;
  children?: ReactNode;
}) {
  const { t } = useTranslation();

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b py-4">
      <Button
        variant="outline"
        className="h-11 px-4 text-base"
        disabled={isPending}
        onClick={ask}
      >
        {label}
      </Button>
      {!code && <p className="text-sm text-muted-foreground">{hint}</p>}
      {code && (
        <p role="status" className="flex flex-wrap items-baseline gap-x-3">
          <span className="font-mono text-xl font-semibold tracking-widest">
            {code}
          </span>
          <span className="text-sm text-muted-foreground">
            {t("machines.validUntil", { time: validUntil })}
          </span>
        </p>
      )}
      {code && children}
      {failed && (
        <p role="alert" className="basis-full font-semibold text-destructive">
          {t("machines.codeFailed")}
        </p>
      )}
    </div>
  );
}
