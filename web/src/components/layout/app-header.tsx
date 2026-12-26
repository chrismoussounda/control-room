import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { Mark } from "@/components/layout/mark";
import { MachinePicker } from "@/components/machines/machine-picker";
import { useLogout, useSignedIn } from "@/hooks/use-auth";
import { useHubStatus } from "@/hooks/use-hub-status";
import { useLanguage } from "@/hooks/use-language";
import { useTheme } from "@/hooks/use-theme";
import { cn } from "@/lib/utils";

const control =
  "min-h-11 px-1 text-sm text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:outline-2";

export function AppHeader() {
  const { t } = useTranslation();
  const status = useHubStatus();
  const signedIn = useSignedIn();
  const logout = useLogout();
  const { other, switchLanguage } = useLanguage();
  const { theme, cycle } = useTheme();

  return (
    <header className="border-b-2 border-rule">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-4 px-4 py-2 md:px-7">
        <Link to="/" className="flex items-center gap-x-4">
          <Mark />
          <span className="font-heading text-2xl font-semibold tracking-tight">
            {t("app.name")}
          </span>
        </Link>
        <div className="ml-auto flex flex-wrap items-center gap-x-4">
          {signedIn && <MachinePicker />}
          {signedIn && status !== "unknown" && (
            <span
              className={cn(
                "text-sm",
                status === "connected"
                  ? "text-muted-foreground"
                  : "font-semibold text-destructive",
              )}
            >
              {t(`app.${status}`)}
            </span>
          )}
          <button
            type="button"
            className={control}
            aria-label={t(`app.language.${other}`)}
            onClick={switchLanguage}
          >
            {other.toUpperCase()}
          </button>
          <button
            type="button"
            className={control}
            aria-label={t("theme.change")}
            onClick={cycle}
          >
            {t(`theme.${theme}`)}
          </button>
          {signedIn && (
            <Link
              to="/machines"
              className={cn(control, "inline-flex items-center")}
            >
              {t("machines.title")}
            </Link>
          )}
          {signedIn && (
            <button
              type="button"
              className={control}
              disabled={logout.isPending}
              onClick={() => logout.mutate()}
            >
              {t("login.signOut")}
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
