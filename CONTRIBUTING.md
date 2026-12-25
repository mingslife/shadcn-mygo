# Contributing to shadcn-mygo

Thanks for wanting to contribute! Bug reports, fixes, new components, docs improvements and
test coverage are all welcome. This guide explains how the project is developed and how to
get your change merged.

## Prerequisites

- Go **1.27.3** or later
- [MyGo](https://github.com/egoist/mygo) is pulled in automatically as a dependency

## Development workflow

The repository follows [Git Flow](https://nvie.com/posts/a-successful-git-branching-model/)
with pull requests:

- `main` — production branch. Only release and hotfix merges land here, and every merge is
  tagged with a semantic version.
- `develop` — integration branch. All day-to-day work targets `develop`.
- `feature/*` — feature branches created from `develop` and merged back into `develop`.
- `release/*`, `hotfix/*` — managed by maintainers.

**Do not open pull requests against `main`.** Always target `develop`.

### 1. Fork the repository

Fork [mingslife/shadcn-mygo](https://github.com/mingslife/shadcn-mygo) to your own GitHub
account, then clone your fork:

```bash
git clone https://github.com/<your-username>/shadcn-mygo.git
cd shadcn-mygo
git remote add upstream https://github.com/mingslife/shadcn-mygo.git
git fetch upstream
```

### 2. Create a feature branch from `develop`

```bash
git checkout develop
git pull upstream develop
git checkout -b feature/short-description
```

Branch names use lowercase words separated by hyphens, for example
`feature/tool-timeout` or `feature/badge-icon-padding`. Keep each branch focused on one
change.

### 3. Develop

Make your changes with small, logical commits (see [Commit messages](#commit-messages)).
When adding or changing a component:

- Keep the component in its own `components/<name>` package and re-export it from
  `components/components.go` so both import styles stay in sync.
- Build styles from theme tokens (`theme.TokensOf()`, `theme.Adaptive(...)`) rather than
  hard-coded colors, so light and dark mode keep working.
- Add or update tests. Rendering tests use `ui.Tester` and run without a display.
- Keep comments and docs concise: state the conclusion and constraints, not Go basics.

Before opening a pull request, run:

```bash
gofmt -w .
go vet ./...
go test ./...
```

### 4. Push and open a pull request

Push the branch to your fork:

```bash
git push -u origin feature/short-description
```

Then open a pull request from your fork's `feature/*` branch into
`mingslife/shadcn-mygo`'s **`develop`** branch.

In the PR description:

- Explain what changed and why.
- Link the related issue, if there is one.
- Mention how you verified the change (`go test`, screenshots, etc.).
- Call out any breaking changes or follow-up work.

### 5. Review and merge

A maintainer will review the PR. Address feedback with additional commits on the same
branch; keep the discussion in the PR. Once approved, the branch is merged into `develop`
and deleted. If `develop` has moved on, rebase or merge `develop` into your branch to
resolve conflicts before merging.

## Commit messages

Commit messages are written in English and use the form `type: description`:

```text
fix: align dropdown menu item padding with nova
```

Use one of these types:

| Type | Meaning |
|---|---|
| `func` | A small feature or new function. Use `func` rather than `feat`, so changes are split into small increments. |
| `fix` | A bug fix, including logic fixes made during development. |
| `refactor` | Code restructuring without changing behavior. |
| `impr` | A small design or implementation improvement. |
| `perf` | Performance improvement. |
| `apm` | Monitoring, tracing or error logging only. |
| `chore` | Minor housekeeping, such as removing unused comments. |
| `mod` | Only `go.mod` / `go.sum` dependency changes. |
| `conf` | Only configuration file changes. |
| `docs` | Documentation changes only. |
| `style` | Formatting or import cleanup only. |
| `test` | Tests only. |
| `typo` | Spelling fixes. |
| `wip` | Work in progress, used sparingly. |

## Reporting issues

When filing a bug, include:

- Go and MyGo versions.
- The platform you run on (macOS, Linux, Windows, iOS, Android or WebAssembly).
- A minimal reproduction, if possible.
- What you expected and what happened instead.

## Thank you

Every contribution helps make shadcn-mygo better for everyone who builds Go UIs. Thank you
for taking the time to report issues, improve the code, write tests and share ideas — it is
genuinely appreciated!
