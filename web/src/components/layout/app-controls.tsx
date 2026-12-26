import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useLogout, useSignedIn } from "@/hooks/use-auth";
import { useLanguage } from "@/hooks/use-language";
import { useTheme } from "@/hooks/use-theme";

export const control =
  "min-h-11 px-1 text-sm text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:outline-2";

export function AppControls({ children }: { children?: ReactNode }) {
  const { t } = useTranslation();
  const signedIn = useSignedIn();
  const logout = useLogout();
  const { other, switchLanguage } = useLanguage();
  const { theme, cycle } = useTheme();

  return (
    <>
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
      {children}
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
    </>
  );
}
