import { expect, it } from "vitest";
import { diffFiles } from "./git-diff";

it("reads the files of a diff and numbers their lines", () => {
  const files = diffFiles(
    [
      "diff --git a/notes.sql b/notes.sql",
      "index 1..2 100644",
      "--- a/notes.sql",
      "+++ b/notes.sql",
      "@@ -4,2 +4,2 @@ context",
      " same",
      "--- an old comment",
      "+++ a new one",
      "@@ -20 +20,2 @@",
      " end",
      "+last",
      "\\ No newline at end of file",
      "diff --git a/old name.png b/new name.png",
      "similarity index 100%",
      "rename from old name.png",
      "rename to new name.png",
      "",
    ].join("\n"),
  );
  expect(files).toEqual([
    {
      name: "notes.sql",
      added: 2,
      removed: 1,
      notes: [],
      lines: [
        { change: "same", number: 4, text: "same" },
        { change: "removed", number: 5, text: "-- an old comment" },
        { change: "added", number: 5, text: "++ a new one" },
        { change: "gap", text: "" },
        { change: "same", number: 20, text: "end" },
        { change: "added", number: 21, text: "last" },
        { change: "gap", text: "No newline at end of file" },
      ],
    },
    {
      name: "new name.png",
      added: 0,
      removed: 0,
      notes: [
        "similarity index 100%",
        "rename from old name.png",
        "rename to new name.png",
      ],
      lines: [],
    },
  ]);
});

it("reads nothing in an empty diff", () => {
  expect(diffFiles("")).toEqual([]);
});
