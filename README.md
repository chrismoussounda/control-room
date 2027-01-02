# Régie

A control room for Claude Code sessions: see and drive every session of every profile on every machine, from a phone or any browser.

## Parts

- `cmd/agent`: runs on each machine, starts sessions and shells in pseudo-terminals, reads local session files and keeps one outgoing link to the hub. It listens on no port.
- `cmd/hub`: one server that agents connect out to; it serves the web app, signs its owner in with passkeys, relays each machine's API and keeps the machines, the logins and a journal in SQLite.
- `web/`: the React app with the session list of every machine, the terminals, the machines page and the login.

## Run it

Build the hub with the web app inside, and the agent:

```sh
pnpm --dir web install
pnpm --dir web exec vite build --outDir ../internal/webui/dist --emptyOutDir
go build -tags webui -o bin/ ./cmd/hub
go build -o bin/ ./cmd/agent
```

Start the hub. It listens on the loopback interface only and prints a one-time code while no passkey exists:

```sh
bin/hub serve
```

Open http://localhost:7420, type the code and create the passkey. Then enrol this machine with the code and the command the Machines page gives, and link it:

```sh
bin/agent enrol -hub http://localhost:7420 -code XXXX-XXXX
bin/agent connect
```

The page lists the open sessions of every linked machine, kept up to date as they change, and opens terminals on the machine you pick: a shell, or a new Claude session under one of its profiles. With several machines, one menu groups the profiles by machine and marks those not signed in; the machine filter at the top narrows it. A terminal keeps running when the page is closed; open it again from the list. On a phone or a touch screen, a bar under the terminal gives the keys its keyboard lacks: Esc, Tab, Shift+Tab, Ctrl, ^C and the arrows. A finger scrolls the terminal, or the program in it when that one scrolls by itself. While its Claude session waits for an answer, it also offers 1 to 4 and Enter. The keyboard of a phone opens on a tap in the terminal.

A session that shares its work with another one says so, in the list and in its conversation: they are open in the same folder, or on the same branch of the same repository in two copies, on two machines too. It says so while one of them is at work, and stands out when both are. Two worktrees on their own branches share nothing.

Under the form, each Claude profile shows what is left of its five-hour and weekly limits, when they reset and its sessions at work, and the form starts on the profile with the most room. Each session at work counts for ten points of the five hours, for every profile it may belong to when profiles share a sessions folder, and what is left of the week is weighed by the time left to spend it: a week that resets in a few hours is there to be used first. Claude Code gives these figures to a status line only, after the first answer of a session: put the agent's own in the `settings.json` of every profile folder. A profile with no open session keeps the last figures it had.

```json
{
  "statusLine": {
    "type": "command",
    "command": "C:/path/to/bin/agent.exe status-line"
  }
}
```

`agent best-profile` prints the name of the profile the form would start on, for a script that opens a session by itself; it ends with an error when no profile has known limits and room left.

When the shared browser of a machine runs, the first page also lists its spaces. Open one to watch it live; **Take control** holds the Claude session back while you tap, scroll, type or go to an address, until you give control back or leave it for five minutes. While you have control, **Page size** sets the page to the size of a phone, a tablet, a computer, your own screen, or any other; the session is told. The agent keeps the token of the shared browser to itself: the hub and the page only get pictures and send actions.

**Projects** shows where each project stands: its branches, the commits not pushed, your open pull requests with their checks, the sessions open in it, and what its last handoff leaves to do. Give the agent the folder that holds your projects:

```sh
bin/agent connect -projects C:/work
```

A project is a folder right under it with a `HANDOFF*.md` file, at its top or in `backups`. The page shows the first section of that file whose title says `Open now`, `Read first` or `Next`, so keep one such section at the top; the whole file is one tap away. The pull requests are read with the GitHub CLI (`gh`), signed in on that machine. The agent only reads. With `-only shop,notes` it shows these projects and no other, for a hub that must not get the rest. `autostart on` takes the same flags. **Files** opens the folder of the project, to read, download or send a file of up to 7 MB: one that is already there is never replaced, and names that usually hold secrets, such as `.env` or `*.key`, are not shown.

The name of a session opens its conversation, which follows what is said while the page is open; long texts are shortened, with **Show all** to read the rest, up to 512 KB. Pictures typed or read there show as thumbnails that open full screen. Each tool call shows what it did in a few lines and opens on the rest: a command with its output, an edit as a diff, a checklist. While the session works, a line at the end tells what it is doing, for how long and with how many output tokens; Claude Code writes its transcript block by block, so an answer appears one block at a time. A session opened by hand takes your messages too, through the inbox that Claude Code opens for other sessions. Claude is told that no user typed them, so they never count as your permission, commands such as `/compact` do not run, and a session that asks for nothing holds them until you accept them there, unless its `crossSessionInbound` setting says otherwise. For the rest, **Take over** moves the session: the agent ends the original Claude process, leaves the programs it had started alone, and goes on with the same session in a terminal of its own, while the page stays on the conversation. A session at work or waiting for an answer asks for a second press, since what it is doing, or its question, is cut; Claude is then told to go on, or to ask again.

The conversation of a session that runs in a terminal of the agent has a message box at its foot. What was left in the field of the terminal is dropped when a message is sent. A message shows as soon as it is sent, marked as on its way until Claude has it. One sent while Claude works is read as soon as it can be, and a button beside it interrupts what Claude is doing. When the session asks a question that the conversation shows, its options and Enter take the place of the box, with a field for an answer in your own words; the agent refuses an answer meant for an earlier question, and a message while a question is open. A permission, whose choices only the terminal shows, several questions asked at once, a question that is not in the conversation yet, and what a command such as `/context` prints, are read in the terminal, one link away in both directions.

**Side question**, or `/btw` in the message box, asks Claude something apart from the work, on any open session: a copy of the conversation answers, without tools, and the session never knows. It uses the plan as a message does.

The Machines page turns on notifications for the device it is opened on: the hub sends one when a session still waits after ten seconds, and a tap opens its terminal, or its conversation if it runs in none. The page can be installed as an app from the browser's menu. When the hub comes back with another version, the page offers to reload.

Under each connected machine, the same page gives its free memory and disk, with a warning when less than 10 GB of disk is left, and the sessions whose programs use the most memory, Claude Code itself not counted. The figures are measured on Windows and Linux, where a memory limit set on the user or the service counts as the memory of the machine; other machines show none.

On the same page, **I'm busy** tells every connected machine that you cannot answer. The sessions there go on without you: a question is sent back to the session, which checks the choices, picks one and writes down why; pushes, pull requests, merges, deletions and the like are held until **I'm back**; a session that stops on a question goes on once. At your first message once you are back, the session is given the questions it had asked meanwhile, to ask them again. This is a net under the rules you give your sessions and no wall: a script that does it goes through. Each absence starts a new list of what was done meanwhile, under the button. Claude Code asks the agent through hooks, in the `settings.json` of every profile folder; they do nothing else while you are not busy.

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "AskUserQuestion|Bash|PowerShell",
        "hooks": [
          { "type": "command", "command": "C:/path/to/bin/agent.exe busy-hook" }
        ]
      }
    ],
    "Stop": [
      { "hooks": [{ "type": "command", "command": "C:/path/to/bin/agent.exe busy-hook" }] }
    ],
    "UserPromptSubmit": [
      { "hooks": [{ "type": "command", "command": "C:/path/to/bin/agent.exe busy-hook" }] }
    ]
  }
}
```

An agent started with `-config` keeps the state beside that file: give the hook the same one, as in `agent.exe busy-hook -config D:/regie/work.json`, or it sees no busy state at all.

Put the hooks in only once the agent has the `busy-hook` command: an older one refuses it with an exit code that blocks every command of the session.

`hub enrol` and `hub passkey` print a one-time code from the console, for a machine or for a new device, when no signed-in page is at hand.

## Answer questions from the conversation

With this hook in the `settings.json` of every profile folder, the questions of a session show in its conversation with all their choices, also for a session opened by hand:

```json
{
  "hooks": {
    "PermissionRequest": [
      {
        "matcher": "AskUserQuestion",
        "hooks": [{ "type": "command", "command": "C:/path/to/bin/agent.exe question-hook", "timeout": 86400 }]
      }
    ]
  }
}
```

The question stays in the terminal too, and the first answer counts. Put the hook in only once the agent has the command.

## Rules of a project

`rules.json`, beside the config of the agent, lists the rules each repository follows:

```json
{
  "projects": {
    "owner/repository": {
      "rules": ["one-open-pull-request", "no-force-push", "no-ai-trailer"],
      "block": false
    }
  }
}
```

With this hook in the `settings.json` of every profile folder, each command is checked before it runs. The session and the user are warned, or the command is refused when `block` is true:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash|PowerShell",
        "hooks": [{ "type": "command", "command": "C:/path/to/bin/agent.exe rules-hook" }]
      }
    ]
  }
}
```

A repository that is not in the list is left alone.

## Heavy jobs

Builds and test suites of several sessions can run together as long as the machine's memory allows. Start them through the agent:

```sh
bin/agent run -memory 700 -what "web tests" -- pnpm test
```

It waits until the memory it asks for is free, runs the command and ends with its exit code. Jobs start in the order they came, but a smaller one may pass one that does not fit yet, for five minutes at most. After thirty minutes without room, or the time given with `-wait`, it stops with exit code 75 and the command has not run. On Linux with systemd each job runs in a box of its own: past the memory it asked for it is killed, and all the jobs together are kept within what the other programs leave, so that a job that grows cannot slow down the rest. The commands listed in `.regie/heavy.json` wait but have no such limit. A job that ends or is killed gives its place back; on Windows and Linux, killing `agent run` ends its command too.

`-needs phone` names something only one job can hold; any name will do. To hold it over several commands, a Claude session runs `agent turn take -needs phone -what "screen walk"`, then `agent turn free`; the end of the session frees it too. Meanwhile the session's own `agent run -needs phone` passes. So does an `agent run` started by another one, for what that one has. `agent turn status` lists the jobs that run and wait; the Machines page shows them too, and there one that waits can be put first, and one started with `agent run` can be stopped. The command then has five seconds to end, and `agent run` says that the user stopped it, with exit code 3. The memory is measured on Windows and Linux: elsewhere jobs wait for what they name with `-needs` alone.

To make the heavy commands of a project wait without `agent run` in front, list them in `.regie/heavy.json` at its root, with the memory each needs in MB; the first `match` that fits counts. It is a regular expression for one program with its arguments, those in quotes left out; start it with `^`, or it also fits a command that only names the program, as `grep vitest` does:

```json
{
  "commands": [
    { "match": "^((npx|pnpm exec) )?vitest|^pnpm test", "memory": 700 }
  ]
}
```

and put the hook in the `settings.json` of every profile folder, under `PreToolUse`, `PostToolUse` and `PostToolUseFailure`:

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

Put it under `Stop` and `UserPromptSubmit` too, without the `matcher`: they give back the place of a command you refused.

The command starts anyway after nine minutes, or the time given with `-wait`, which must stay under the timeout of the hook. The file is looked for from the folder of the session upwards, or from the one a leading `cd` goes to; a project without it never waits. As for `busy-hook`, put it in only once the agent has the command.

## Ask before a push

A Claude session asks for a push, a pull request or a merge from its repository and waits for the answer:

```sh
bin/agent ask push -checks "all tests pass"
bin/agent ask pr -title "feat: search by name" -body-file pr.md
bin/agent ask merge -base origin/main
```

The request shows on the first page with its commits and its diff, and the devices that take notifications hear of it. Yes takes two presses, and a word can go with either answer. `agent ask` then prints the word and ends with exit code 0 for yes, 3 for no, or 4 when the branch has moved: a yes is for the commit that was shown and no other. The request goes away with the command, so let the session run it in the background. It does nothing by itself: the session does the push after the yes. What `-checks` says is the session's own words; the results of `agent check` show apart from it, and go on being filled while the request waits. Without `-base`, a push is compared with the same branch on `origin`, and the rest with the main branch of `origin`.

For a session to use it, say so in the project's `CLAUDE.md`.

### Ask for an admin command

A session that has no admin rights asks the user to run a command for it:

```sh
bin/agent ask admin -title "Install a C compiler" -command "sudo apt-get install -y gcc" -body-file why.md
```

Régie shows the reason and the command, with a button to copy it. Régie never runs it: the user does, from an account that has the rights, then answers Done or No. Exit codes are those above. `-command-file` reads a command of several lines, and one with characters that do not show is refused. Done is the user's word, not a proof: the session checks the result by itself.

## Write to another session

A Claude session writes to another one of this machine, whatever their profiles:

```sh
bin/agent message "name or id of the session" "The migration is done, you can rebase"
bin/agent message -file note.md "name or id of the session"
```

`agent sessions` lists the open sessions. The message goes in the inbox Claude Code opens for each session: a session at rest wakes up, one at work reads it between two steps. The command ends with an error when the conversation does not show the message within five seconds. A message is never the user's yes, and a session that asks for no permissions has its messages held until the user accepts them.

A session of another machine linked to the same hub is reached as `machine/session`. The machine that receives decides, and nothing is open at first:

```sh
bin/agent message -open path/to/project
bin/agent message "cloud/name of the session" "The build is ready"
bin/agent message -close path/to/project
```

On a machine linked to several hubs, whose settings are in folders `regie`, `regie-vps` and so on, the command finds by itself the hub that knows the other machine.

Two sessions can exchange 20 messages in ten minutes, both ways counted. The hub's journal keeps who wrote to whom, never the text.

Claude Code documents the inbox but not the form of its messages, so a new version can break this command.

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

`each` are light checks for every commit, `last` the full ones for the last commit only. `run` goes to `cmd` on Windows and to `sh` elsewhere, `memory` is in MB, 1000 when none is given, and a check with `paths` runs only for changes that touch them, told as Git pathspecs.

```sh
bin/agent check
bin/agent check status
```

`agent check` starts all that has not passed yet, as many at once as the memory allows, in the same list as `agent run`. It ends with exit code 0 once all have passed. The full checks run where you are, on committed files only. The light ones run in a Git worktree of their own, removed at the end; `lend` names the folders Git does not hold that it needs, which are linked and not copied, so a light check must not write in them. The commits are those since the main branch of `origin`, or since `-base`.

A result is kept for the content that was checked and the text of the check: a rebase that changes no file keeps it, and a check stopped before its end is told as cut, never as passed. The results and the logs are beside the agent's config, in `agent.json.checks`.

## Start with the machine

`agent autostart on` and `hub autostart on` start the program without a window each time you sign in to Windows, with the flags given after `on` (those of `connect` and of `serve`); `autostart off` takes it back. What it says goes to a log file beside the config or the database, by default `agent.json.log` and `hub.db.log` in `%AppData%\regie`. On Linux they add a systemd unit of the user, `regie-agent.service` or `regie-hub.service`, and the files are in `~/.config/regie`; `loginctl enable-linger` makes it start with the machine, before anyone signs in, and `systemctl --user start regie-agent` starts it at once. Claude Code is looked for in the `PATH` you had when you turned it on. One agent runs per config: a second `agent connect` says so and stops, and `agent enrol` moves the running one to the new hub. It runs the binary from the folder it is in, so put that where it can stay.

## Reach it from other devices

The hub and the agents never get a public port. Put the hub's machine and your devices in one Tailscale network, let Tailscale publish the hub's loopback port over HTTPS inside that network, and tell the hub the name people type, because passkeys are bound to it:

```sh
tailscale serve --bg 7420
bin/hub serve -url https://<machine>.<tailnet>.ts.net
```

Agents on other machines enrol with that same address. A passkey belongs to one address: one created on `localhost` does not sign in under the Tailscale name, so run `hub passkey` and create one there.

## Security

- Every route but the agents' and the login ones needs a login; requests that come from another site or under another host name are refused.
- A machine holds a token of its own, kept in its user's settings folder; revoking the machine in the Machines page cuts its link at once.
- One-time codes last 10 minutes and work once; five wrong codes lock the door for a minute.
- The journal keeps sign-ins, new passkeys, enrolments, revocations each terminal opened or closed and each session taken over through the hub. It does not keep what is typed.

## Develop

Run the hub for the Vite address, then the dev server, which proxies `/api` to the hub:

```sh
go run ./cmd/hub serve -url http://localhost:5173
pnpm --dir web dev
```

`agent serve` still offers the agent's API on the loopback interface, without a login, for work on the agent alone; `agent sessions` prints the session table.

## Contributing

Code structure, branches, commits and pull requests: see [CONTRIBUTING.md](CONTRIBUTING.md).
