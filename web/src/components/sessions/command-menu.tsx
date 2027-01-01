import { useTranslation } from "react-i18next";
import { useCommands } from "@/hooks/use-commands";

export function CommandMenu({
  machineId,
  sessionId,
  draft,
  pick,
}: {
  machineId: string;
  sessionId: string;
  draft: string;
  pick: (text: string) => void;
}) {
  const { t } = useTranslation();
  const commands = useCommands(machineId, sessionId, draft);
  if (!commands) return null;
  const { found, isPending, isError } = commands;

  if (found.length === 0)
    return (
      <p role="status" className="pt-2 text-sm text-muted-foreground">
        {t(
          isPending
            ? "conversation.commands.loading"
            : isError
              ? "conversation.commands.failed"
              : "conversation.commands.none",
        )}
      </p>
    );
  return (
    <ul
      aria-label={t("conversation.commands.title")}
      className="max-h-60 overflow-y-auto overscroll-contain border-b border-rule"
    >
      {found.map(({ name, description, arguments: hint }) => (
        <li key={name} className="border-b border-rule last:border-b-0">
          <button
            type="button"
            className="min-h-11 w-full py-2 text-left"
            // Taking the focus from the field would close the phone's keyboard.
            onMouseDown={(event) => event.preventDefault()}
            onClick={() => pick(`/${name} `)}
          >
            <span className="font-mono text-sm font-semibold break-words">
              /{name}
            </span>
            {hint && (
              <span className="font-mono text-sm break-words text-muted-foreground">
                {" "}
                {hint}
              </span>
            )}
            {description && (
              <span className="line-clamp-2 text-sm text-muted-foreground">
                {description}
              </span>
            )}
          </button>
        </li>
      ))}
    </ul>
  );
}
