import { ChevronRight } from "lucide-react";
import { useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { useHandoffSearch } from "@/hooks/use-handoff-search";
import { pagesOf, type HandoffPart } from "@/lib/handoff-parts";
import type { Handoff } from "@/lib/project-schema";

export function HandoffReader({ handoff }: { handoff: Handoff }) {
  const { t } = useTranslation();
  const { title, text } = handoff.current;
  const { wanted, setWanted, searching, found, others } = useHandoffSearch(
    handoff.whole,
    title,
  );

  return (
    <>
      {title ? (
        <>
          <h3 className="pb-2 font-semibold break-words">{title}</h3>
          <Pages text={text} />
        </>
      ) : (
        <p>{t("projects.noSection")}</p>
      )}
      {others.length > 0 && (
        <section aria-labelledby="rest-title">
          <SectionHeading
            id="rest-title"
            title={t("projects.rest")}
            count={others.length}
          />
          <input
            type="search"
            aria-label={t("projects.search")}
            placeholder={t("projects.search")}
            className="my-3 h-11 w-full border bg-background px-3 text-base"
            value={wanted}
            onChange={(event) => setWanted(event.target.value)}
          />
          {searching && (
            <p role="status" className="pb-2 text-sm text-muted-foreground">
              {t("projects.found", { count: found.length })}
            </p>
          )}
          {searching
            ? found.map((part, index) => (
                <Fold
                  key={index}
                  title={part.title || t("projects.start")}
                  hint={part.line}
                >
                  <Pages text={part.text} />
                </Fold>
              ))
            : others.map((part, index) => <Part key={index} part={part} />)}
        </section>
      )}
    </>
  );
}

function Part({ part }: { part: HandoffPart }) {
  const { t } = useTranslation();
  return (
    <Fold title={part.title || t("projects.start")} count={part.parts.length}>
      {part.parts.length > 0 ? (
        part.parts.map((inner, index) => <Part key={index} part={inner} />)
      ) : (
        <Pages text={part.text} />
      )}
    </Fold>
  );
}

function Fold({
  title,
  hint,
  count = 0,
  children,
}: {
  title: string;
  hint?: string;
  count?: number;
  children: ReactNode;
}) {
  const [open, setOpen] = useState(false);
  return (
    <details
      className="group/fold border-b"
      open={open}
      onToggle={(event) => {
        event.stopPropagation();
        setOpen(event.currentTarget.open);
      }}
    >
      <summary className="flex min-h-11 cursor-pointer list-none items-start gap-2 py-3 [&::-webkit-details-marker]:hidden">
        <ChevronRight
          aria-hidden
          className={`mt-0.5 size-4 shrink-0 text-muted-foreground transition-transform motion-reduce:transition-none ${open ? "rotate-90" : ""}`}
        />
        <span className="min-w-0 flex-1 break-words">
          {title}
          {hint && (
            <span className="block text-sm text-muted-foreground">{hint}</span>
          )}
        </span>
        {count > 0 && (
          <span className="font-mono text-xs leading-6 text-muted-foreground">
            {count}
          </span>
        )}
      </summary>
      {open && <div className="pb-4 pl-6">{children}</div>}
    </details>
  );
}

function Pages({ text }: { text: string }) {
  const { t } = useTranslation();
  const [shown, setShown] = useState(1);
  const pages = pagesOf(text);
  return (
    <>
      {pages.slice(0, shown).map((page, index) => (
        <MessageMarkdown key={index} text={page} />
      ))}
      {shown < pages.length && (
        <Button
          variant="outline"
          className="mt-3 h-11 w-full"
          onClick={() => setShown(shown + 1)}
        >
          {t("projects.more", { shown, total: pages.length })}
        </Button>
      )}
    </>
  );
}
