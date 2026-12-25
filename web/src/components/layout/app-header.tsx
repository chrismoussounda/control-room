import { useTranslation } from "react-i18next";

export function AppHeader() {
  const { t } = useTranslation();

  return (
    <header className="flex h-14 items-center gap-3 border-b bg-card px-4 md:px-6">
      <span className="font-heading text-lg font-semibold">
        {t("app.name")}
      </span>
    </header>
  );
}
