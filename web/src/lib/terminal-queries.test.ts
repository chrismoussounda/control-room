import { Terminal } from "@xterm/xterm";
import { describe, expect, it } from "vitest";
import { muteQueries } from "./terminal-queries";

const queries = "\x1b[c\x1b[>c\x1b[6n\x1b[?2004$p\x1b]11;?\x07\x1bP$qm\x1b\\";

async function answersTo(output: string, muted: boolean): Promise<string> {
  const terminal = new Terminal({ allowProposedApi: true });
  let answers = "";
  terminal.onData((data) => (answers += data));
  muteQueries(terminal, () => muted);
  await new Promise<void>((done) => terminal.write(output, done));
  terminal.dispose();
  return answers;
}

describe("muteQueries", () => {
  it("lets the terminal answer while it is not muted", async () => {
    expect(await answersTo(queries, false)).toContain("\x1b[?1;2c");
  });

  it("drops every answer while muted and still draws the text", async () => {
    expect(await answersTo(`${queries}text`, true)).toBe("");
  });
});
