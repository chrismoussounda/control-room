import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { FileScreen } from "@/components/files/file-screen";
import { FolderScreen } from "@/components/files/folder-screen";

export const Route = createFileRoute("/machines/$machineId/files/$name")({
  validateSearch: z.object({
    at: z.string().optional(),
    file: z.string().optional(),
  }),
  component: FilesPage,
});

function FilesPage() {
  const { machineId, name } = Route.useParams();
  const { at = "", file } = Route.useSearch();
  const place = { machine: machineId, project: name };
  return file ? (
    <FileScreen key={file} file={{ ...place, at: file }} />
  ) : (
    <FolderScreen key={at} folder={{ ...place, at }} />
  );
}
