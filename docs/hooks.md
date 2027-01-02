# Hooks

Claude Code talks to the agent through its settings. Each part is optional; put it in the `settings.json` of every profile folder.

- Add a hook only once the agent has its command: an older agent refuses it with an exit code that can block every command of the session.
- An agent started with `-config` keeps its state beside that file. Give the hook the same one, as in `agent.exe busy-hook -config D:/regie/work.json`.
- The agents of a machine linked to several hubs, in the folders `regie`, `regie-vps` and so on of your settings folder, share the busy mode and its list: the hook needs no `-config`, and either page turns it on or off.

## Limits of each profile

Claude Code gives its limits to a status line only, after the first answer of a session:

```json
{
  "statusLine": {
    "type": "command",
    "command": "C:/path/to/bin/agent.exe status-line"
  }
}
```

- The same command gives the circle under the message box: the context of the session, its two limits, and how long its cache stays warm. Add `-handoff 200000` to measure the context against the size at which you hand a session over to a new one, and not against its whole window.
- A profile with no open session keeps the last figures it had.
- The best profile is the one with the most room. Each session at work counts for ten points of the five hours, and a week that resets soon is used first.
- `agent best-profile` prints its name, for a script. It ends with an error when no profile has known limits and room left.

## Questions

The questions of a session show in its conversation with all their choices, also for a session opened by hand:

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

The question stays in the terminal too, and the first answer counts.

## Busy mode

**I'm busy**, on the Machines page, tells every connected machine that you cannot answer:

- a question goes back to the session, which picks a choice and writes down why;
- pushes, pull requests, merges, deletions and the like are held until **I'm back**;
- a session that stops on a question goes on once;
- at your first message once you are back, the session asks its questions again.

The page lists what was done meanwhile. This is a net under the rules you give your sessions, not a wall: a script gets through.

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

## Rules of a project

`rules.json`, beside the config of the agent, lists the rules each repository follows:

```json
{
  "projects": {
    "owner/repository": {
      "rules": ["one-open-pull-request", "no-force-push", "no-ai-trailer", "user-yes", "pull-request-text", "up-to-date"],
      "headings": ["### SUMMARY", "### TESTING PERFORMED"],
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

`user-yes` wants a yes given in Régie (`agent ask push`, `pr` or `merge`) in the last seven days, for the very commit that is pushed, proposed or merged, and for the branch it is pushed to or the base it goes into. The command has to be written out in full, as in `git push origin feat/name` or `gh pr merge 12`. The rule reports what it cannot read for sure, such as a bare `git push`, a branch in a variable, a push after a commit on the same line or `gh pr merge --auto`, and every tag or deletion of a remote branch. A yes said elsewhere is not known to it, so keep `block` at false if you also say yes in the conversation.

`pull-request-text` wants a text given with `--body` or `--body-file`, with each of the `headings` on its own line and no `@@WORD@@` left to fill. `up-to-date` asks `origin` for the last commit of the base, and wants it in the branch before a pull request is opened.

A repository that is not in the list is left alone.

### Reminder at the start of a session

Rules that no command can check are put in Markdown files, beside `rules.json`:

- `reminders/everywhere.md`, for every session;
- `reminders/owner/repository.md`, in small letters, for the sessions of that repository.

With this hook, a session gets the file of its project, then the one for every project, when it starts and after its context was cleared or compacted:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup|clear|compact",
        "hooks": [{ "type": "command", "command": "C:/path/to/bin/agent.exe rules-hook", "timeout": 10 }]
      }
    ]
  }
}
```

The two files together hold 10,000 characters at most, the limit of Claude Code. Over it, the session gets neither and the terminal shows an error. Leave out what `CLAUDE.md` already says. The files stay on the machine.
