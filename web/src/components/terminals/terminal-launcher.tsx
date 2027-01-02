import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useTerminalLauncher } from "@/hooks/use-terminal-launcher";
import { ProfileRooms } from "./profile-rooms";

// iOS Safari zooms the page when a focused field has text under 16 px.
const blank =
  "h-11 border-0 border-b border-rule bg-transparent px-1 font-mono text-base outline-none md:text-sm focus-visible:border-b-2 focus-visible:border-primary";

type Group = ReturnType<typeof useTerminalLauncher>["groups"][number];

function TargetOptions({ group }: { group: Group }) {
  const { t } = useTranslation();
  return (
    <>
      <option value={group.shell}>{t("terminals.shell")}</option>
      {group.profiles.map((profile) => (
        <option key={profile.key} value={profile.key}>
          {t(
            profile.signedOut
              ? "terminals.claudeSignedOut"
              : "terminals.claude",
            {
              profile: profile.name,
            },
          )}
        </option>
      ))}
    </>
  );
}

export function TerminalLauncher() {
  const { t } = useTranslation();
  const launcher = useTerminalLauncher();

  return (
    <form
      onSubmit={launcher.submit}
      aria-label={t("terminals.new")}
      className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-2 border-b py-4 font-heading text-lg @3xl/page:flex @3xl/page:flex-wrap"
    >
      <span>{t("terminals.sentence.open")}</span>
      <select
        aria-label={t("terminals.what")}
        className={blank}
        value={launcher.target}
        onChange={(event) => launcher.setTarget(event.target.value)}
      >
        {launcher.several
          ? launcher.groups.map((group) => (
              <optgroup
                key={group.id}
                label={
                  group.online
                    ? group.name
                    : t("machines.offlineName", { name: group.name })
                }
                disabled={!group.online}
              >
                <TargetOptions group={group} />
              </optgroup>
            ))
          : launcher.groups.map((group) => (
              <TargetOptions key={group.id} group={group} />
            ))}
      </select>
      {launcher.several && (
        <>
          <span>{t("terminals.sentence.on")}</span>
          <span className="min-w-0 truncate pl-2 font-mono text-base @3xl/page:px-1 @3xl/page:text-sm">
            {launcher.machine}
          </span>
        </>
      )}
      <span>{t("terminals.sentence.in")}</span>
      <input
        aria-label={t("terminals.folder")}
        className={`${blank} min-w-0 pl-2 @3xl/page:min-w-48 @3xl/page:flex-1 @3xl/page:pl-1`}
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
        className="col-span-2 mt-3 h-11 px-5 font-sans text-base font-semibold @3xl/page:mt-0"
        disabled={launcher.isPending || !launcher.canOpen}
      >
        {t("terminals.open")}
      </Button>
      {launcher.signedOut && (
        <p className="col-span-2 font-sans text-sm text-muted-foreground @3xl/page:basis-full">
          {t("terminals.signedOut")}
        </p>
      )}
      {launcher.groups.map((group) => (
        <ProfileRooms
          key={group.id}
          machine={launcher.several ? group.name : undefined}
          rooms={group.rooms}
        />
      ))}
      {launcher.failure && (
        <p
          role="alert"
          className="col-span-2 font-sans text-base font-semibold text-destructive @3xl/page:basis-full"
        >
          {t(`terminals.failure.${launcher.failure}`)}
        </p>
      )}
    </form>
  );
}
