import { memo } from "react";
import Markdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { CopyPanel } from "@/components/layout/copy-button";
import { nodeText } from "@/lib/node-text";
import { cn } from "@/lib/utils";

const plugins = [remarkGfm];

// A picture's address in a conversation could be any site's: loading it would tell that site who reads.
const components: Components = {
  a: ({ href, children }) => (
    <a href={href} target="_blank" rel="noreferrer">
      {children}
    </a>
  ),
  img: ({ alt }) => <em>{alt}</em>,
  pre: ({ node, children }) => (
    <CopyPanel
      text={nodeText(node).replace(/\n$/, "")}
      tone="muted"
      className="my-3"
    >
      <pre>{children}</pre>
    </CopyPanel>
  ),
  table: ({ children }) => (
    <div className="my-3 overflow-x-auto">
      <table>{children}</table>
    </div>
  ),
};

const blocks = cn(
  "min-w-0 break-words [&>:first-child]:mt-0 [&>:last-child]:mb-0",
  "[&>blockquote]:max-w-[90ch] [&>ol]:max-w-[90ch] [&>p]:max-w-[90ch] [&>ul]:max-w-[90ch]",
  "[&_p]:my-3 [&_a]:underline [&_a]:underline-offset-4",
  "[&_h1]:mt-5 [&_h1]:mb-2 [&_h1]:font-heading [&_h1]:text-xl [&_h1]:font-semibold",
  "[&_h2]:mt-5 [&_h2]:mb-2 [&_h2]:font-heading [&_h2]:text-lg [&_h2]:font-semibold",
  "[&_h3]:mt-4 [&_h3]:mb-1 [&_h3]:font-semibold",
  "[&_ul]:my-3 [&_ul]:list-disc [&_ul]:pl-5 [&_ol]:my-3 [&_ol]:list-decimal [&_ol]:pl-6 [&_li]:my-1",
  "[&_code]:bg-muted [&_code]:px-1 [&_code]:font-mono [&_code]:text-[0.875em]",
  "[&_pre]:min-h-11 [&_pre]:overflow-x-auto [&_pre]:bg-muted [&_pre]:p-3 [&_pre]:pr-12 [&_pre_code]:p-0",
  "[&_blockquote]:border-l-2 [&_blockquote]:border-rule [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground",
  "[&_th]:border [&_th]:px-2 [&_th]:py-1 [&_th]:text-left [&_td]:border [&_td]:px-2 [&_td]:py-1 [&_td]:align-top",
  "[&_hr]:my-4",
);

export const MessageMarkdown = memo(function MessageMarkdown({
  text,
}: {
  text: string;
}) {
  return (
    <div className={blocks}>
      <Markdown remarkPlugins={plugins} components={components}>
        {text}
      </Markdown>
    </div>
  );
});
