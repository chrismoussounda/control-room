import { useNavigate } from "@tanstack/react-router";
import { Search } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

const longest = 100;

export function SearchForm({
  machine,
  project,
  text = "",
}: {
  machine: string;
  project: string;
  text?: string;
}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const [typed, setTyped] = useState(text);
  const find = typed.trim();

  return (
    <form
      role="search"
      className="mt-4 flex"
      onSubmit={(event) => {
        event.preventDefault();
        if (!find || find === text) return;
        void navigate({
          to: "/machines/$machineId/files/$name",
          params: { machineId: machine, name: project },
          search: { find },
          replace: text !== "",
        });
      }}
    >
      <input
        type="search"
        aria-label={t("files.find")}
        placeholder={t("files.find")}
        maxLength={longest}
        value={typed}
        onChange={(event) => setTyped(event.target.value)}
        className="h-11 min-w-0 flex-1 border bg-background px-3 text-base"
      />
      <button
        type="submit"
        aria-label={t("files.search")}
        title={t("files.search")}
        disabled={!find}
        className="flex size-11 shrink-0 items-center justify-center border border-l-0 disabled:opacity-50"
      >
        <Search aria-hidden className="size-5" />
      </button>
    </form>
  );
}
