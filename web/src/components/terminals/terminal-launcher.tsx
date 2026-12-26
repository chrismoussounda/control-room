import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useTerminalLauncher } from "@/hooks/use-terminal-launcher";
import { shellTarget } from "@/lib/terminal-stream";

const field =
  "h-11 rounded-lg border bg-background px-3 text-base outline-none focus-visible:ring-3 focus-visible:ring-ring/50";

export function TerminalLauncher() {
  const { t } = useTranslation();
  const launcher = useTerminalLauncher();

  return (
    <form
      onSubmit={launcher.submit}
      aria-label={t("terminals.new")}
      className="flex flex-col gap-3 rounded-lg border p-4 md:flex-row md:items-end"
    >
      <label className="flex flex-col gap-1 text-sm text-muted-foreground">
        {t("terminals.what")}
        <select
          className={field}
          value={launcher.target}
          onChange={(event) => launcher.setTarget(event.target.value)}
        >
          <option value={shellTarget}>{t("terminals.shell")}</option>
          {launcher.profiles.map((profile) => (
            <option key={profile} value={profile}>
              {t("terminals.claude", { profile })}
            </option>
          ))}
        </select>
      </label>
      <label className="flex flex-1 flex-col gap-1 text-sm text-muted-foreground">
        {t("terminals.folder")}
        <input
          className={field}
          value={launcher.cwd}
          onChange={(event) => launcher.setCwd(event.target.value)}
          placeholder={t("terminals.folderHint")}
          autoCapitalize="off"
          autoCorrect="off"
          spellCheck={false}
        />
      </label>
      <Button
        type="submit"
        className="h-11 px-4 text-base"
        disabled={launcher.isPending}
      >
        {t("terminals.open")}
      </Button>
      {launcher.failure && (
        <p role="alert" className="text-base text-destructive md:self-center">
          {t(`terminals.failure.${launcher.failure}`)}
        </p>
      )}
    </form>
  );
}
