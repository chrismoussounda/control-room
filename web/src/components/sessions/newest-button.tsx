import { ArrowDown } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";

export function NewestButton({ onClick }: { onClick: () => void }) {
  const { t } = useTranslation();
  return (
    <Button
      variant="outline"
      className="absolute bottom-full left-1/2 mb-4 h-11 -translate-x-1/2 px-4 text-base dark:bg-background"
      onClick={onClick}
    >
      <ArrowDown aria-hidden />
      {t("conversation.newest")}
    </Button>
  );
}
