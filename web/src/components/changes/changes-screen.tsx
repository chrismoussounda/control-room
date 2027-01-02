import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { Skeleton } from "@/components/ui/skeleton";
import { useChanges } from "@/hooks/use-changes";
import { ChangedPlace } from "./changed-place";

export function ChangesScreen({
  machine,
  project,
}: {
  machine: string;
  project: string;
}) {
  const { t } = useTranslation();
  const { places, noRepository, isPending, isError, isReading, readAgain } =
    useChanges(machine, project);

  return (
    <div className="pb-10">
      <PageHead
        oneLine
        title={t("changes.short")}
        note={
          <p className="truncate text-sm text-muted-foreground">
            {t("changes.of", { project })}
          </p>
        }
      >
        <button
          type="button"
          className="min-h-11 text-sm font-semibold underline underline-offset-4 disabled:opacity-50"
          disabled={isReading}
          onClick={readAgain}
        >
          {t(isReading ? "changes.reading" : "changes.again")}
        </button>
      </PageHead>
      {isPending && (
        <div role="status" aria-label={t("changes.loading")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {isError && (
        <p role="alert" className="py-4 font-semibold text-destructive">
          {t("changes.failed")}
        </p>
      )}
      {places?.length === 0 && (
        <p className="py-6 text-sm text-muted-foreground">
          {t(noRepository ? "changes.noRepository" : "changes.none")}
        </p>
      )}
      {places && places.length > 0 && (
        <ul aria-label={t("changes.title")}>
          {places.map((place) => (
            <ChangedPlace
              key={place.folder}
              machine={machine}
              project={project}
              place={place}
              startsOpen={places.length === 1}
            />
          ))}
        </ul>
      )}
    </div>
  );
}
