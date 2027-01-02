# Régie

A control room for Claude Code: see, answer and drive every session of every profile on every machine, from a phone or any browser.

- **Every session in one list**, the ones that wait for you first, with a notification on your phone.
- **Conversations**: read them live, write to any open session, answer its questions, take it over.
- **Subagents**: see those at work under their session, open one, write to it.
- **Side by side** on a computer: sessions, terminals and browser pages in tabs and panes that you split, size and maximise.
- **Terminals** in the browser: a shell or a new Claude session, on the machine and the profile with the most room.
- **Projects**: branches, commits not pushed, pull requests with their checks, and what the last handoff leaves to do.
- **Requests**: a session asks for a push, a pull request or a merge, and waits for your yes.
- **Busy mode**: while you are away, sessions go on without you and hold what needs you.
- **Heavy jobs**: builds and tests of several sessions wait for free memory instead of slowing the machine down.

The page is in English and in French.

![Three sessions side by side, on a computer](docs/images/sessions.png)

| A conversation | A question of Claude | A project |
|---|---|---|
| ![A session at work, on a phone](docs/images/conversation.png) | ![The choices of a question, on a phone](docs/images/question.png) | ![A project, on a phone](docs/images/project.png) |

## How it works

| Part | Role |
|---|---|
| `cmd/agent` | Runs on each machine: starts terminals, reads the local session files, keeps one outgoing link to the hub. Listens on no port. |
| `cmd/hub` | One server the agents connect to: serves the page, signs its owner in with passkeys, relays each machine, keeps its state in SQLite. |
| `web/` | The React app. |

Agents run on Windows and Linux.

## Install

Needs Go 1.27, Node with pnpm, and Claude Code on each machine.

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

Open http://localhost:7420, type the code and create the passkey. Then link this machine, with the code the Machines page gives:

```sh
bin/agent enrol -hub http://localhost:7420 -code XXXX-XXXX
bin/agent connect -projects C:/work
```

`-projects` is the folder that holds your projects; leave it out to have no Projects page.

## Documentation

- [The page](docs/page.md): sessions, conversations, terminals, projects, machines.
- [Hooks](docs/hooks.md): limits of each profile, questions, busy mode, rules of a project.
- [Requests and messages](docs/sessions.md): what a session can ask you, and tell another session.
- [Heavy jobs and checks](docs/jobs.md): `agent run` and `agent check`.
- [Running it for good](docs/deploy.md): start with the machine, reach it from a phone.

## Security

- Every route but the agents' and the login ones needs a login; requests that come from another site or under another host name are refused.
- A machine holds a token of its own, kept in its user's settings folder; revoking the machine in the Machines page cuts its link at once.
- One-time codes last 10 minutes and work once; five wrong codes lock the door for a minute.
- The journal keeps sign-ins, new passkeys, enrolments, revocations, each terminal opened or closed and each session taken over through the hub. It does not keep what is typed.

## Develop

Run the hub for the Vite address, then the dev server, which proxies `/api` to the hub:

```sh
go run ./cmd/hub serve -url http://localhost:5173
pnpm --dir web dev
```

`agent serve` still offers the agent's API on the loopback interface, without a login, for work on the agent alone; `agent sessions` prints the session table.

Code structure, branches, commits and pull requests: see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
