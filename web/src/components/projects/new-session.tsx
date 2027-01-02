import { Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useNewSession } from "@/hooks/use-new-session";

export function NewSession({
  machineId,
  folder,
}: {
  machineId: string;
  folder: string;
}) {
  const { t } = useTranslation();
  const session = useNewSession(machineId, folder);
  if (session.offered.length === 0) return null;

  return (
    <div className="mt-3">
      <div className="flex gap-2">
        <Button
          className="h-12 flex-1 basis-40 px-2 text-base font-semibold"
          disabled={session.opening}
          onClick={session.open}
        >
          <Plus aria-hidden />
          {t(session.opening ? "projects.new.opening" : "projects.new.open")}
        </Button>
        {session.offered.length > 1 && (
          <select
            aria-label={t("projects.new.profile")}
            className="h-12 min-w-0 flex-1 basis-40 border bg-background px-1 text-base"
            value={session.profile}
            disabled={session.opening}
            onChange={(event) => session.choose(event.target.value)}
          >
            {session.offered.map((profile) => (
              <option key={profile}>{profile}</option>
            ))}
          </select>
        )}
      </div>
      {session.failure && (
        <p role="alert" className="pt-2 text-sm text-destructive">
          {t(`projects.new.failure.${session.failure}`)}
        </p>
      )}
    </div>
  );
}
