# Requests and messages

Commands a Claude session runs by itself. For a session to use them, say so in the `CLAUDE.md` of the project.

## Ask before a push

```sh
bin/agent ask push -checks "all tests pass"
bin/agent ask pr -title "feat: search by name" -body-file pr.md
bin/agent ask merge -base origin/main
```

The request shows on the first page with its commits and its diff, and notifies your devices. Yes takes two presses, or your passkey for a merge, and a word can go with either answer.

| Exit code | Meaning |
|---|---|
| 0 | yes, for the commit that was shown and no other |
| 3 | no |
| 4 | the branch has moved |

- `agent ask` does nothing by itself: the session pushes after the yes.
- The request goes away with the command, so let the session run it in the background.
- What `-checks` says is the word of the session; the results of [`agent check`](jobs.md#check-a-branch) show apart from it.
- Without `-base`, a push is compared with the same branch on `origin`, and the rest with its main branch.

## Ask for an admin command

```sh
bin/agent ask admin -title "Install a C compiler" -command "sudo apt-get install -y gcc" -body-file why.md
```

Régie shows the reason and the command to copy, and never runs it: you do, then answer Done or No. The exit codes are the same.

- `-command-file` reads a command of several lines. One with characters that do not show is refused.
- Done is your word, not a proof: the session checks the result.

## Ask before an action

```sh
bin/agent ask action -title "Reload the proxy" -command "sudo systemctl reload caddy" -body-file why.md
```

The same, but the session runs the command by itself after the yes: once, in the folder shown, and nothing else. `-body-file` says why, and how to go back.

- The yes asks for your passkey each time, with the lock of your device. It counts for the request as the page showed it, once, for five minutes.
- The answer goes back to the command that waits, never as a message.
- Claude Code may still ask you, or refuse the command: this yes changes none of its settings.
- Anyone who holds an open login can add a passkey or open a terminal: this confirms that the yes is meant, and does not replace signing out of a device you lose.
- Update the hub before the agents, then reload the open pages: an older page cannot give this yes, and shows no request of a machine that has one.

## Write to another session

```sh
bin/agent message "name or id of the session" "The migration is done, you can rebase"
bin/agent message -file note.md "name or id of the session"
```

- `agent sessions` lists the open sessions of this machine, whatever their profiles.
- A session at rest wakes up; one at work reads the message between two steps.
- The command ends with an error when the conversation does not show the message within five seconds.
- A message is never your yes, and a session that bypasses permissions holds it until you accept it.
- Two sessions can exchange 20 messages in ten minutes, both ways counted.

A session of another machine on the same hub is `machine/session`. The machine that receives decides, and nothing is open at first:

```sh
bin/agent message -open path/to/project
bin/agent message "cloud/name of the session" "The build is ready"
bin/agent message -close path/to/project
```

- A machine linked to several hubs finds by itself the one that knows the other machine.
- The journal of the hub keeps who wrote to whom, never the text.

Claude Code documents the inbox but not the form of its messages, so a new version can break this command.
