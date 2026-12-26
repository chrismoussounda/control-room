import { journalResponseSchema, type JournalEntry } from "@/lib/journal-schema";
import { call } from "./http";

export const journalApi = {
  async list(): Promise<JournalEntry[]> {
    const response = await call("/api/journal");
    return journalResponseSchema.parse(await response.json()).entries;
  },
};
