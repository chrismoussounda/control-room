import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useNewVersion } from "@/hooks/use-new-version";

export function NewVersion() {
  const { t } = useTranslation();
  if (!useNewVersion()) return null;

  return (
    <div
      role="alert"
      className="flex flex-wrap items-center justify-between gap-x-4 border-b border-rule py-2"
    >
      <p className="font-semibold">{t("app.newVersion")}</p>
      <Button
        className="h-11 px-4 text-base"
        onClick={() => window.location.reload()}
      >
        {t("app.reload")}
      </Button>
    </div>
  );
}
