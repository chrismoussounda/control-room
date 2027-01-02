# Heavy jobs and checks

## Run a job when there is room

```sh
bin/agent run -memory 700 -what "web tests" -- pnpm test
```

- It waits until the memory it asks for, in MB, is free, runs the command and ends with its exit code.
- `-disk 2000` asks for room on the disk too, in MB. It is measured where your home folder is, and what a job asks for is kept for it for fifteen minutes after its start.
- Jobs start in the order they came. A smaller one may pass one that does not fit yet, for five minutes at most, or longer when it asks for nothing the other lacks.
- After thirty minutes without room, or the time given with `-wait`, it stops with exit code 75 and the command has not run.
- Killing `agent run` ends its command too, on Windows and Linux.
- On Linux with systemd, a job that passes the memory it asked for is killed, and all the jobs together keep within what the other programs leave.
- Memory and disk are measured on Windows and Linux only.

`agent turn status` and the Machines page list the jobs. There, one that waits can be put first and one that runs can be stopped: its command has five seconds to end, and `agent run` ends with exit code 3.

### Things only one job can hold

`-needs phone` names such a thing; any name will do. To hold it over several commands:

```sh
bin/agent turn take -needs phone -what "screen walk"
bin/agent turn free
```

The jobs of the same session pass meanwhile, and the end of the session frees it.

### Without `agent run` in front

List the heavy commands of a project in `.regie/heavy.json`, at its root:

```json
{
  "commands": [
    { "match": "^((npx|pnpm exec) )?vitest|^pnpm test", "memory": 700 }
  ]
}
```

- `memory` and `disk` are in MB; one of them is enough.
- `match` is a regular expression for one program with its arguments, those in quotes left out. The first that fits counts.
- Start it with `^`, or it also fits a command that only names the program, as `grep vitest` does.
- The file is looked for from the folder of the session upwards, or from the one a leading `cd` goes to. A project without it never waits.

Then put the hook under `PreToolUse`, `PostToolUse` and `PostToolUseFailure`, and under `Stop` and `UserPromptSubmit` without the `matcher`:

```json
{
  "matcher": "Bash|PowerShell",
  "hooks": [
    {
      "type": "command",
      "command": "C:/path/to/bin/agent.exe turn-hook",
      "timeout": 600,
      "statusMessage": "Waiting for room"
    }
  ]
}
```

The command starts anyway after nine minutes, or the time given with `-wait`, which must stay under the timeout of the hook. These commands have no memory limit.

## Check a branch

A project lists its checks in `.regie/checks.json`, read from the commit:

```json
{
  "lend": ["web/node_modules"],
  "each": [
    {
      "name": "go vet",
      "run": "go vet ./...",
      "memory": 350,
      "paths": ["*.go", "go.mod"]
    }
  ],
  "last": [
    {
      "name": "web tests",
      "run": "pnpm test",
      "folder": "web",
      "env": { "CI": "1" },
      "memory": 800,
      "paths": ["web"]
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `each` | light checks, for every commit |
| `last` | full checks, for the last commit only |
| `run` | goes to `cmd` on Windows, to `sh` elsewhere |
| `memory` | in MB, 1000 when none is given |
| `disk` | in MB, none by default |
| `paths` | Git pathspecs: the check runs only for changes that touch them |
| `lend` | folders Git does not hold, linked into the worktree of the light checks, which must not write in them |

```sh
bin/agent check
bin/agent check status
```

- `agent check` starts all that has not passed yet, as many at once as the memory and the disk allow, and ends with exit code 0 once all have passed.
- The commits are those since the main branch of `origin`, or since `-base`.
- Full checks run where you are, on committed files only. Light ones run in a Git worktree of their own, removed at the end.
- A result is kept for the content that was checked: a rebase that changes no file keeps it. A check stopped before its end is never told as passed.
- Results and logs are beside the config of the agent, in `agent.json.checks`.
