import {
  filesSchema,
  searchSchema,
  type FileList,
  type SearchResult,
} from "@/lib/file-schema";
import { call, machinePath } from "./http";

export interface FilePlace {
  machine: string;
  project: string;
  at: string;
}

const path = ({ machine, project, at }: FilePlace, end: "file" | "files") =>
  `${machinePath(machine)}/projects/${encodeURIComponent(project)}/${end}?${new URLSearchParams({ at })}`;

export const filesApi = {
  async list(folder: FilePlace): Promise<FileList> {
    const response = await call(path(folder, "files"));
    return filesSchema.parse(await response.json());
  },

  async search(
    machine: string,
    project: string,
    text: string,
  ): Promise<SearchResult> {
    const response = await call(
      `${machinePath(machine)}/projects/${encodeURIComponent(project)}/search?${new URLSearchParams({ for: text })}`,
    );
    return searchSchema.parse(await response.json());
  },

  async read(file: FilePlace): Promise<Uint8Array<ArrayBuffer>> {
    const response = await call(path(file, "file"));
    return new Uint8Array(await response.arrayBuffer());
  },

  async send(file: FilePlace, content: File) {
    await call(path(file, "file"), {
      method: "POST",
      headers: { "Content-Type": "application/octet-stream" },
      body: await content.arrayBuffer(),
    });
  },
};
