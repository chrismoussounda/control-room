# Contributing

## Layout

```
cmd/agent/            entry point of the per-machine agent
cmd/hub/              entry point of the hub
internal/<domain>/    one package per domain (session, terminal, relay, auth, store, hub, ...)
web/                  React app, served by the hub
```

## Go

- One package per domain under `internal/`; `cmd/` only wires packages together.
- Errors are wrapped with `%w` and compared with `errors.Is` / `errors.As`.
- Every call that can block takes a `context.Context`.
- Code that differs by system lives in `_windows.go` / `_unix.go` files behind one shared interface; where Linux has its own, in `_windows.go` / `_linux.go` / `_other.go`.
- Tests sit next to the code (`*_test.go`), table-driven where it fits.
- Formatting and lint: `gofmt`, `goimports` and the linters in `.golangci.yml`.

## Web (React, TypeScript)

- `lib/api/<domain>.ts`: the only place that talks to the hub, typed, one object per domain; `lib/api/index.ts` re-exports.
- `lib/query-keys.ts`: every TanStack Query key. `lib/<thing>-schema.ts`: Zod schemas and their types.
- `hooks/use-<domain>.ts`: data hooks that own query keys, cache refreshes and toasts; form and table logic in their own hooks.
- `components/<domain>/`: render only, no `useQuery`, `useMutation` or `useForm`. `components/ui/` is shadcn, `components/layout/` the app shell.
- `routes/`: thin pages. `stores/`: client-only state. `i18n/`: every user-facing string.
- Tests next to the code (`*.test.ts(x)`); screen tests mock the hub at the HTTP edge.
- Tooling: pnpm, ESLint, Prettier, Vitest. Lock files change only through pnpm.

## Comments

None by default. Write one only for a rule, a reason or a trap that the code and names cannot show.

## Branches

- `main` is always green; work never lands on it directly.
- One branch per change, cut from `main`: `<type>/<short-kebab-name>` (`feat/session-list`, `fix/pty-resize`).
- One open pull request at a time.

## Commits

- Conventional Commits with a scope: `type(scope): subject`, English, imperative, short.
- Types: `feat`, `fix`, `refactor`, `chore`, `docs`, `test`, `perf`, `ci`.
- One commit is one scoped change that compiles on its own (`go vet ./...`, `pnpm typecheck`); the full checks run on the last commit of the branch.
- Before a pull request is open, fold fixes into the commit they belong to (`--fixup` + autosquash). After, add commits on top; never force-push.

## Pull requests

- A whole feature goes in one pull request, made of small commits.
- Title in Conventional Commits form; body follows `.github/PULL_REQUEST_TEMPLATE.md`, keeping only the items that apply.
- Merged with a merge commit.

## Checks

Run all of them before opening a pull request; CI runs the same on Linux and Windows.

```sh
go mod tidy -diff
go vet ./...
golangci-lint run
go test -race -count=1 ./...
```

The hub's embedded web app sits behind the `webui` build tag; with a built app in `internal/webui/dist`:

```sh
go vet -tags webui ./...
go test -tags webui -count=1 ./internal/webui
```

In `web/`:

```sh
pnpm typecheck
pnpm lint
pnpm format:check
pnpm test
pnpm build
```

## Private details

No machine names, IP addresses, tailnet names, tokens or keys in the repository: they go in local config files or CI secrets.
