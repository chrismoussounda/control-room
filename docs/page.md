# The page

## Sessions

- The list holds the open sessions of every linked machine and follows them live. The machine filter at the top narrows it.
- A note tells when two sessions share their work: same folder, or same branch of the same repository in two copies, even on two machines. Two worktrees on their own branches share nothing.
- When the shared browser of a machine runs, its spaces are listed too. Open one to watch it live.
  - **Take control** holds the Claude session back while you tap, scroll, type or go to an address, until you give control back or stop for five minutes.
  - **Page size** sets the page to a phone, a tablet, a computer, your own screen or any other size.
  - The token of the shared browser stays with the agent.

## Conversation

- The name of a session opens its conversation. Long texts are shortened; **Show all** reads the rest, up to 512 KB. Pictures open full screen.
- Each tool call shows a few lines and opens on the rest: a command with its output, an edit as a diff, a checklist.
- While the session works, a line at the end tells what it does, for how long and with how many output tokens.
- A circle under the message box shows what runs out first: the context, the five hours or the week. Tap it for the rest. It needs the [status line](hooks.md#limits-of-each-profile).
- **Side question**, or `/btw`, asks Claude something apart from the work: a copy of the conversation answers, without tools, and the session never knows. It uses the plan as a message does.

### Write to a session

| | In a terminal of the agent | Opened by hand |
|---|---|---|
| Text | yes | yes, through the inbox Claude Code opens for other sessions |
| Commands such as `/compact` | yes | no |
| Interrupt, change the mode, send now | yes | no |
| Counts as your permission | yes | no: Claude is told that no user typed it |
| Answer a question | yes | with the [question hook](hooks.md#questions) |

- A message sent while Claude works is read as soon as it can be.
- A session opened by hand that bypasses permissions holds your message until you accept it there, unless its `crossSessionInbound` setting says otherwise.
- While a question is open, its options take the place of the message box, and the agent refuses an answer meant for an earlier question.
- Permissions, and what a command such as `/context` prints, are read in the terminal, one link away.
- Sending a message drops what was left in the field of the terminal.

### Subagents

- The subagents at work are listed under their session. The page of the session lists all of them, with the finished and the stopped ones. Open one to read its conversation live, in a page or a tab of its own.
- In a terminal of the agent, what you write goes straight to a subagent at work, as if you had opened its view there. The terminal goes back to the main chat right after.
- For a session opened by hand, or a subagent that has ended, the session passes your message on word for word, in its own turn. An ended one goes on from there.
- The agent refuses to write when the terminal has too few rows to list the subagents, or when two at work have the same description.
- A permission that a subagent asks for is one of its session.

### Take over

**Take over** moves a session opened by hand to a terminal of the agent. The agent ends the original Claude process, leaves the programs it had started alone, and goes on with the same session.

A session at work, or that waits for an answer, asks for a second press, since this cuts its work or drops its question. Claude is then told to go on, or to ask again.

## Terminals

- The form opens a shell, or a Claude session under one of the profiles of the machine.
- It shows what is left of the limits of each profile and starts on the one with the most room: see [how it is chosen](hooks.md#limits-of-each-profile).
- A terminal keeps running when the page is closed.
- On a touch screen, a bar gives Esc, Tab, Shift+Tab, Ctrl, ^C and the arrows, and a finger scrolls. While Claude waits for an answer, it also offers 1 to 4 and Enter.

## Projects

Give the agent the folder that holds your projects:

```sh
bin/agent connect -projects C:/work
```

- A project is a folder right under it with a `HANDOFF*.md` file, at its top or in `backups`.
- The page shows its branches, the commits not pushed, your open pull requests with their checks, its open sessions, and the first section of the handoff titled `Open now`, `Read first` or `Next`.
- Pull requests are read with the GitHub CLI (`gh`), signed in on that machine.
- **New session** opens Claude in the folder of the project, on the profile with the most room or the one you pick.
- **Past conversations** lists the last 20 held in its folder, on the machine shown. Open one to read it, or **Resume** it in a terminal of the agent, on the profile with the most room among those that hold it.
  - A long conversation (half of the `-handoff` tokens of the [status line](hooks.md#limits-of-each-profile), or 100k without it) first offers to **write the handoff**, which costs less than going on with it. While its cache lasts, it opens on the profile that ran it.
  - When no profile has room left, nothing is opened.
- **Changes not committed** shows, for each folder of the project and each worktree cut from it, the files that no commit holds, with their lines. Files that may hold a secret are counted, not shown.
- The field at the top of **Files** searches a text in the files that git knows or could add, whatever its case, and opens a file at the line found.
- **Files** reads, downloads or sends a file of up to 7 MB. It never replaces one, and names that usually hold secrets, such as `.env` or `*.key`, are not shown.
- `-only shop,notes` shows these projects and no other.

## Machines

- Enrol or revoke a machine, add a device, read the journal.
- Turn on notifications for the device: the hub sends one when a session still waits after ten seconds.
- See the free memory and disk of each machine, on Windows and Linux, with the sessions that use the most and a warning under 10 GB of disk.
- **I'm busy** starts the [busy mode](hooks.md#busy-mode).

The page can be installed as an app from the menu of the browser. It offers to reload when the hub has a new version.
