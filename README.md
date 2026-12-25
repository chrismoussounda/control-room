# Régie

A control room for Claude Code sessions: see and drive every session of every profile on every machine, from a phone or any browser.

## Parts

- `cmd/agent`: runs on each machine, starts sessions and shells in pseudo-terminals and reads local session files.
- `cmd/hub`: one always-on server that agents connect out to; serves the web app and sends notifications.
- `web/`: the React app (installable PWA) with the session list and terminal.

## Run it

```sh
go run ./cmd/agent sessions
go run ./cmd/agent serve
```

Then, in `web/`, open the session list on http://localhost:5173:

```sh
pnpm install
pnpm dev
```

## Contributing

Code structure, branches, commits and pull requests: see [CONTRIBUTING.md](CONTRIBUTING.md).
