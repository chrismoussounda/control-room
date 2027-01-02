import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";

export function NotFound() {
  const { t } = useTranslation();

  return (
    <div className="border-b py-10">
      <h1 className="font-heading text-lg text-muted-foreground italic">
        {t("app.notFound")}
      </h1>
      <Link
        to="/"
        className="mt-2 flex min-h-11 w-fit items-center underline underline-offset-4"
      >
        {t("app.home")}
      </Link>
    </div>
  );
}
