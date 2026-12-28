import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useTerminalLauncher } from "@/hooks/use-terminal-launcher";
import { shellTarget } from "@/lib/terminal-stream";
import { ProfileRooms } from "./profile-rooms";

// iOS Safari zooms the page when a focused field has text under 16 px.
const blank =
  "h-11 border-0 border-b border-rule bg-transparent px-1 font-mono text-base outline-none md:text-sm focus-visible:border-b-2 focus-visible:border-primary";

export function TerminalLauncher() {
  const { t } = useTranslation();
  const launcher = useTerminalLauncher();

  return (
    <form
      onSubmit={launcher.submit}
      aria-label={t("terminals.new")}
      className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-2 border-b py-4 font-heading text-lg md:flex md:flex-wrap"
    >
      <span>{t("terminals.sentence.open")}</span>
      <select
        aria-label={t("terminals.what")}
        className={blank}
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
      {launcher.asksMachine && (
        <>
          <span>{t("terminals.sentence.on")}</span>
          <select
            aria-label={t("machines.one")}
            className={blank}
            value={launcher.machine ?? ""}
            onChange={(event) => launcher.setMachine(event.target.value)}
          >
            {launcher.machines.map((machine) => (
              <option
                key={machine.id}
                value={machine.id}
                disabled={!machine.online}
              >
                {machine.online
                  ? machine.name
                  : t("machines.offlineName", { name: machine.name })}
              </option>
            ))}
          </select>
        </>
      )}
      <span>{t("terminals.sentence.in")}</span>
      <input
        aria-label={t("terminals.folder")}
        className={`${blank} min-w-0 pl-2 md:min-w-48 md:flex-1 md:pl-1`}
        value={launcher.cwd}
        onChange={(event) => launcher.setCwd(event.target.value)}
        placeholder={t("terminals.folderHint")}
        list="terminal-folders"
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
      />
      <datalist id="terminal-folders">
        {launcher.folders.map((folder) => (
          <option key={folder} value={folder} />
        ))}
      </datalist>
      <Button
        type="submit"
        className="col-span-2 mt-3 h-11 px-5 font-sans text-base font-semibold md:mt-0"
        disabled={launcher.isPending || !launcher.canOpen}
      >
        {t("terminals.open")}
      </Button>
      <ProfileRooms rooms={launcher.rooms} />
      {launcher.failure && (
        <p
          role="alert"
          className="col-span-2 font-sans text-base font-semibold text-destructive md:basis-full"
        >
          {t(`terminals.failure.${launcher.failure}`)}
        </p>
      )}
    </form>
  );
}
