import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  nearestSize,
  pageSize,
  presets,
  sizeLabel,
  type PageSize,
} from "@/lib/page-size";

const names = ["phone", "tablet", "computer"] as const;
const field =
  "h-11 w-20 border-0 border-b border-rule bg-transparent px-1 text-base outline-none focus-visible:border-b-2 focus-visible:border-primary";

export function BrowserSize({
  width,
  height,
  resize,
}: PageSize & { resize: (size: PageSize) => void }) {
  const { t } = useTranslation();
  const [custom, setCustom] = useState<{ width: string; height: string }>();
  const wanted =
    custom && pageSize(Number(custom.width), Number(custom.height));

  function choose(choice: string) {
    if (choice === "custom") {
      setCustom({ width: String(width), height: String(height) });
      return;
    }
    setCustom(undefined);
    if (choice === "screen")
      resize(nearestSize(window.innerWidth, window.innerHeight));
    const name = names.find((name) => name === choice);
    if (name) resize(presets[name]);
  }

  return (
    <form
      className="flex flex-wrap items-center gap-x-3 border-t border-rule"
      onSubmit={(event) => {
        event.preventDefault();
        if (!wanted) return;
        resize(wanted);
        setCustom(undefined);
      }}
    >
      <label className="flex min-h-11 flex-1 items-center gap-3 text-sm">
        {t("browser.size.title")}
        <select
          className="h-11 min-w-0 flex-1 bg-background text-base"
          value={custom ? "custom" : "current"}
          onChange={(event) => choose(event.target.value)}
        >
          <option value="current">{sizeLabel({ width, height })}</option>
          {names.map((name) => (
            <option key={name} value={name}>
              {t(`browser.size.${name}`)} · {sizeLabel(presets[name])}
            </option>
          ))}
          <option value="screen">{t("browser.size.screen")}</option>
          <option value="custom">{t("browser.size.custom")}</option>
        </select>
      </label>
      {custom && (
        <div className="flex items-center gap-2">
          {(["width", "height"] as const).map((side) => (
            <input
              key={side}
              aria-label={t(`browser.size.${side}`)}
              className={field}
              inputMode="numeric"
              value={custom[side]}
              onChange={(event) =>
                setCustom({ ...custom, [side]: event.target.value })
              }
            />
          ))}
          <button
            type="submit"
            disabled={!wanted}
            className="min-h-11 px-3 text-sm underline underline-offset-4 disabled:opacity-50"
          >
            {t("browser.size.apply")}
          </button>
        </div>
      )}
    </form>
  );
}
