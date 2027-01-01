import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import type { useOpenDialog } from "@/hooks/use-open-dialog";
import type { OpenDialog as Dialog } from "@/lib/dialog-schema";

export function OpenDialog({
  dialog,
  choices,
  choose,
  held,
  failed,
}: Omit<ReturnType<typeof useOpenDialog>, "dialog"> & { dialog: Dialog }) {
  const { t } = useTranslation();

  return (
    <div className="mb-4 border-l-2 border-primary pl-3">
      <p className="break-words whitespace-pre-line">{dialog.text}</p>
      <ul className="flex flex-col gap-2 pt-3">
        {dialog.options.slice(0, choices.length).map(({ label, about }, i) => (
          <li key={label}>
            <Button
              variant="outline"
              className="h-auto min-h-11 w-full flex-col items-start gap-0 px-4 py-2 text-left text-base whitespace-normal"
              disabled={held}
              onClick={() => choose(choices[i])}
            >
              {label}
              {about && (
                <span className="text-sm text-muted-foreground">{about}</span>
              )}
            </Button>
          </li>
        ))}
      </ul>
      {failed && (
        <p role="alert" className="pt-2 text-sm text-destructive">
          {t("conversation.dialogFailed")}
        </p>
      )}
    </div>
  );
}
