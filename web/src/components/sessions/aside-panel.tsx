import { Dialog } from "@base-ui/react/dialog";
import { X } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import type { useAside } from "@/hooks/use-aside";
import { MessageMarkdown } from "./message-markdown";
import { SendButton } from "./send-button";

export function AsidePanel({ aside }: { aside: ReturnType<typeof useAside> }) {
  const { t } = useTranslation();
  const [text, setText] = useState("");
  const { exchanges, isAnswering, asking, failure } = aside;

  return (
    <Dialog.Root
      open={aside.open}
      onOpenChange={(open) => (open ? aside.show() : aside.hide())}
    >
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/40" />
        <Dialog.Popup className="fixed inset-y-0 right-0 z-50 flex w-full flex-col border-l border-rule bg-background px-4 outline-none md:max-w-md">
          <div className="flex items-center justify-between border-b border-rule">
            <Dialog.Title className="font-heading text-lg font-semibold">
              {t("conversation.aside.title")}
            </Dialog.Title>
            <Dialog.Close
              aria-label={t("conversation.aside.close")}
              className="-mr-3 grid size-11 place-items-center"
            >
              <X aria-hidden />
            </Dialog.Close>
          </div>
          <div className="flex min-h-0 flex-1 flex-col-reverse overflow-y-auto overscroll-contain">
            <ol className="mb-auto">
              {exchanges.map(({ id, question, state, answer }) => (
                <li key={id} className="border-b border-rule py-4">
                  <p className="font-semibold break-words whitespace-pre-line">
                    {question}
                  </p>
                  {state === "done" ? (
                    <div className="pt-2">
                      <MessageMarkdown text={answer} />
                    </div>
                  ) : (
                    <p role="status" className="pt-2 text-muted-foreground">
                      {t(`conversation.aside.${state}`)}
                    </p>
                  )}
                </li>
              ))}
              {(asking ?? failure) && (
                <li className="py-4">
                  <p className="font-semibold break-words whitespace-pre-line">
                    {asking ?? failure?.question}
                  </p>
                  <p
                    role={asking ? "status" : "alert"}
                    className="pt-2 text-muted-foreground"
                  >
                    {t(
                      asking
                        ? "conversation.aside.answering"
                        : `conversation.aside.${failure?.why ?? "failed"}`,
                    )}
                  </p>
                </li>
              )}
            </ol>
            {exchanges.length === 0 && !asking && !failure && (
              <p className="py-4 text-muted-foreground">
                {t("conversation.aside.about")}
              </p>
            )}
          </div>
          <form
            aria-label={t("conversation.aside.title")}
            className="flex items-end gap-2 border-t border-rule py-2"
            onSubmit={(event) => {
              event.preventDefault();
              if (!text.trim() || isAnswering) return;
              if (aside.ask(text.trim())) setText("");
            }}
          >
            <textarea
              aria-label={t("conversation.aside.question")}
              placeholder={t("conversation.aside.question")}
              className="field-sizing-content max-h-40 min-h-11 min-w-0 flex-1 resize-none border bg-background p-2 text-base"
              rows={1}
              value={text}
              onChange={(event) => setText(event.target.value)}
            />
            <SendButton isSending={isAnswering} canSend={text.trim() !== ""} />
          </form>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
