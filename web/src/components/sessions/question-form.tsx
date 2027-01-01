import { Check } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import type { useAsked } from "@/hooks/use-asked";
import type { Asked } from "@/lib/asked-schema";
import { cn } from "@/lib/utils";

export function QuestionForm({
  asked,
  form,
}: {
  asked: Asked;
  form: ReturnType<typeof useAsked>;
}) {
  const { t } = useTranslation();

  return (
    <form
      aria-label={t("conversation.questions.title")}
      className="mb-4 border-l-2 border-primary pl-3"
      onSubmit={(event) => {
        event.preventDefault();
        if (form.canSend && !form.isSending) form.send();
      }}
    >
      {asked.questions.map((one) => {
        const { picked, own } = form.choiceOf(one);
        return (
          <fieldset
            key={one.question}
            className="min-w-0 pb-5"
            disabled={form.isSending}
          >
            <legend className="pb-2 font-semibold break-words">
              {one.question}
              {one.multiSelect && (
                <span className="block text-sm font-normal text-muted-foreground">
                  {t("conversation.questions.several")}
                </span>
              )}
            </legend>
            <div className="flex flex-col gap-2">
              {one.options.map(({ label, description }) => {
                const on = picked.includes(label);
                return (
                  <button
                    key={label}
                    type="button"
                    aria-pressed={form.sendsAtOnce ? undefined : on}
                    className={cn(
                      "flex min-h-11 w-full items-start gap-3 border px-3 py-2 text-left disabled:opacity-50",
                      on && "border-primary bg-primary/10",
                    )}
                    onClick={() => form.pick(one, label)}
                  >
                    <span className="min-w-0 flex-1 break-words">
                      {label}
                      {description && (
                        <span className="block text-sm text-muted-foreground">
                          {description}
                        </span>
                      )}
                    </span>
                    {on && (
                      <Check
                        aria-hidden
                        className="mt-0.5 size-5 shrink-0 text-primary"
                      />
                    )}
                  </button>
                );
              })}
              <textarea
                aria-label={`${t("conversation.questions.own")} ${one.question}`}
                placeholder={t("conversation.questions.own")}
                className="field-sizing-content max-h-40 min-h-11 w-full resize-none border bg-background p-2 text-base"
                rows={1}
                value={own}
                onChange={(event) => form.write(one, event.target.value)}
              />
            </div>
          </fieldset>
        );
      })}
      {form.failed && (
        <p role="alert" className="pb-2 text-sm text-destructive">
          {t("conversation.questions.failed")}
        </p>
      )}
      <Button
        type="submit"
        className="h-11 w-full text-base"
        disabled={!form.canSend || form.isSending}
      >
        {t(
          form.isSending
            ? "conversation.questions.sending"
            : asked.questions.length > 1
              ? "conversation.questions.sendAll"
              : "conversation.questions.send",
        )}
      </Button>
    </form>
  );
}
