import { useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import type { BrowserAction, BrowserKey } from "@/lib/browser-schema";

const keys: BrowserKey[] = ["Enter", "Backspace", "Tab", "Escape"];

// iOS Safari zooms the page when a focused field has text under 16 px.
const field =
  "h-11 min-w-0 flex-1 border-0 border-b border-rule bg-transparent px-1 text-base outline-none focus-visible:border-b-2 focus-visible:border-primary";
const button = "min-h-11 px-3 text-sm underline underline-offset-4";

export function BrowserKeys({
  act,
  open,
  draft,
  setDraft,
  write,
}: {
  act: (action: BrowserAction) => void;
  open: (address: string) => void;
  draft: string;
  setDraft: (draft: string) => void;
  write: () => void;
}) {
  const { t } = useTranslation();

  const [address, setAddress] = useState("");

  const submit = (use: () => void) => (event: FormEvent) => {
    event.preventDefault();
    use();
  };

  return (
    <div className="border-t border-rule py-2">
      <form className="flex items-center" onSubmit={submit(write)}>
        <input
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          aria-label={t("browser.text")}
          placeholder={t("browser.text")}
          className={field}
          autoComplete="off"
          autoCapitalize="off"
        />
        <button type="submit" className={button}>
          {t("browser.write")}
        </button>
      </form>
      <div
        role="toolbar"
        aria-label={t("browser.keys.title")}
        className="flex flex-wrap"
        // A button that takes the focus from the field would close the phone's keyboard.
        onMouseDown={(event) => event.preventDefault()}
      >
        {keys.map((key) => (
          <button
            key={key}
            type="button"
            className={button}
            onClick={() => act({ do: "key", value: key })}
          >
            {t(`browser.keys.${key}`)}
          </button>
        ))}
        <button
          type="button"
          className={button}
          onClick={() => act({ do: "back" })}
        >
          {t("browser.previous")}
        </button>
      </div>
      <form
        className="flex items-center"
        onSubmit={submit(() => {
          open(address);
          setAddress("");
        })}
      >
        <input
          value={address}
          onChange={(event) => setAddress(event.target.value)}
          aria-label={t("browser.address")}
          placeholder={t("browser.address")}
          className={`${field} font-mono`}
          inputMode="url"
          autoComplete="off"
          autoCapitalize="off"
          spellCheck={false}
        />
        <button type="submit" className={button}>
          {t("browser.go")}
        </button>
      </form>
      <button
        type="button"
        className={`${button} text-left text-muted-foreground`}
        onClick={() => act({ do: "window" })}
      >
        {t("browser.window")}
      </button>
    </div>
  );
}
