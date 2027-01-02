import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { FileScreen } from "@/components/files/file-screen";
import { FolderScreen } from "@/components/files/folder-screen";
import { SearchScreen } from "@/components/files/search-screen";

export const Route = createFileRoute("/machines/$machineId/files/$name")({
  validateSearch: z.object({
    at: z.string().optional(),
    file: z.string().optional(),
    line: z.number().int().positive().optional().catch(undefined),
    find: z.coerce.string().optional(),
  }),
  component: FilesPage,
});

function FilesPage() {
  const { machineId, name } = Route.useParams();
  const { at = "", file, line, find } = Route.useSearch();
  const place = { machine: machineId, project: name };
  if (file)
    return (
      <FileScreen
        key={`${file} ${line}`}
        file={{ ...place, at: file }}
        line={line}
      />
    );
  return find ? (
    <SearchScreen key={find} {...place} text={find} />
  ) : (
    <FolderScreen key={at} folder={{ ...place, at }} />
  );
}
