import type { ReactNode } from "react";
import { usePhoneLayout } from "@/hooks/use-phone-layout";
import { SendButton } from "./send-button";

export function ReplyField({
  title,
  label,
  draft,
  write,
  send,
  isSending,
  canSend,
  children,
}: {
  title: string;
  label: string;
  draft: string;
  write: (text: string) => void;
  send: (options: { now: boolean }) => void;
  isSending: boolean;
  canSend: boolean;
  children?: ReactNode;
}) {
  const phone = usePhoneLayout();
  return (
    <form
      aria-label={title}
      className="flex items-end gap-2 py-2"
      onSubmit={(event) => {
        event.preventDefault();
        send({ now: false });
      }}
    >
      <textarea
        aria-label={label}
        placeholder={label}
        className="field-sizing-content max-h-40 min-h-11 min-w-0 flex-1 resize-none border bg-background p-2 text-base"
        rows={1}
        value={draft}
        onChange={(event) => write(event.target.value)}
        onKeyDown={(event) => {
          // A phone's keyboard has no Shift+Enter: there, Enter is a new line.
          if (phone || event.key !== "Enter" || event.shiftKey) return;
          // Safari ends the composition before the Enter that accepts a word: only 229 marks it.
          if (event.nativeEvent.isComposing || event.keyCode === 229) return;
          event.preventDefault();
          send({ now: event.ctrlKey || event.metaKey });
        }}
      />
      {children}
      <SendButton isSending={isSending} canSend={canSend} />
    </form>
  );
}
