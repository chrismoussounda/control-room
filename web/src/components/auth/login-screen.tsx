import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useLogin } from "@/hooks/use-login";

// iOS Safari zooms the page when a focused field has text under 16 px.
const blank =
  "h-11 w-40 border-0 border-b border-rule bg-transparent px-1 font-mono text-base tracking-widest uppercase outline-none focus-visible:border-b-2 focus-visible:border-primary";

export function LoginScreen() {
  const { t } = useTranslation();
  const login = useLogin();

  return (
    <section aria-labelledby="login-title" className="max-w-xl pt-10">
      <h1
        id="login-title"
        className="border-b border-rule pb-2 font-heading text-2xl font-semibold"
      >
        {t("login.title")}
      </h1>
      {!login.supported ? (
        <p role="alert" className="py-6 font-semibold text-destructive">
          {t("login.unsupported")}
        </p>
      ) : (
        <form
          onSubmit={login.submit}
          aria-label={t("login.title")}
          className="flex flex-wrap items-center gap-x-3 gap-y-3 border-b py-6 font-heading text-lg"
        >
          {login.registering ? (
            <>
              <label htmlFor="login-code">{t("login.code")}</label>
              <input
                id="login-code"
                className={blank}
                value={login.code}
                onChange={(event) => login.setCode(event.target.value)}
                autoCapitalize="characters"
                autoComplete="one-time-code"
                autoCorrect="off"
                spellCheck={false}
                required
              />
              <Button
                type="submit"
                className="h-11 px-5 font-sans text-base font-semibold"
                disabled={login.isPending}
              >
                {t("login.create")}
              </Button>
              <p className="basis-full font-sans text-sm text-muted-foreground">
                {t("login.codeHint")}
              </p>
            </>
          ) : (
            <Button
              type="submit"
              className="h-11 px-5 font-sans text-base font-semibold"
              disabled={login.isPending}
            >
              {t("login.signIn")}
            </Button>
          )}
          {login.failure && (
            <p
              role="alert"
              className="basis-full font-sans text-base font-semibold text-destructive"
            >
              {t(`login.failure.${login.failure}`)}
            </p>
          )}
        </form>
      )}
      {login.supported && login.canSwitch && (
        <button
          type="button"
          className="min-h-11 text-sm text-muted-foreground underline underline-offset-4 hover:text-foreground"
          onClick={login.switchMode}
        >
          {login.registering ? t("login.haveOne") : t("login.addDevice")}
        </button>
      )}
    </section>
  );
}
