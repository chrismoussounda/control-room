import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";

export function HubUnreachable({ retry }: { retry: () => void }) {
  const { t } = useTranslation();

  return (
    <div
      role="alert"
      className="mt-6 flex flex-wrap items-center gap-4 border-y border-destructive py-4"
    >
      <p className="font-semibold text-destructive">{t("sessions.error")}</p>
      <Button variant="outline" className="h-11 px-4 text-base" onClick={retry}>
        {t("sessions.retry")}
      </Button>
    </div>
  );
}
