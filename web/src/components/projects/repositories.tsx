import { useTranslation } from "react-i18next";
import type { ProjectRepository } from "@/lib/project-schema";

export function Repositories({
  repositories,
}: {
  repositories: ProjectRepository[];
}) {
  const { t } = useTranslation();

  return (
    <ul className="text-sm text-muted-foreground">
      {repositories.map(({ folder, branch, unpushed }) => (
        <li key={folder} className="break-words">
          {folder && <span>{folder} </span>}
          <span className="inline-block max-w-full font-mono break-words">
            {branch || t("projects.noBranch")}
          </span>
          {unpushed ? (
            <strong className="font-semibold text-foreground">
              {" "}
              {t("projects.unpushed", { count: unpushed })}
            </strong>
          ) : null}
        </li>
      ))}
    </ul>
  );
}
