# Mortgage Calculator agent guide

Read [the README](README.md) for the framework implementations and run commands.
Each framework directory is its own application. Before Iced work, also read
[its architecture notes](iced/Agents.md). Keep framework-specific architecture
and tests with the relevant implementation; inspect its actual manifest and
commands rather than assuming one root build covers every application.

Scope changes to the selected implementation and shared behaviour actually
covered by the assignment. Record relevant build/test commands and any platform
or GUI validation limits in the PR. For documentation-only changes, check
Markdown links and run `git diff --check`.

## Development workflow

Before assigned implementation or PR work, read
[the contribution and publication rules](CONTRIBUTING.md).

From the repository root, run `mise trust && mise install`, then
`mise run setup:wails-frontend` to install frozen dependencies and build the
assets embedded by Go. Run `mise run check` for the full Go, Rust and Svelte
gate or `mise run test` for Go and Rust tests alone. Use `mise run check:rust`,
`mise run check:go` and `mise run check:wails-frontend` for focused checks.
Keep checks and tests non-mutating and compare `git status --short` before
and after verification. See the [README](README.md) for platform prerequisites
and optional Wails tooling.

Forgejo is private; GitHub is public. The framework comparison and application
instructions remain available in this checkout without private dependencies.

## Agent skills

### Issue tracker

Forgejo (`maverick/mortgage-calc`) via `fj -R Forgejo`. See [docs/agents/issue-tracker.md](docs/agents/issue-tracker.md).

### Triage labels

Canonical labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See [docs/agents/triage-labels.md](docs/agents/triage-labels.md).

### Domain docs

Single-context (`GLOSSARY.md` and `docs/adr/` at the repo root, created lazily when needed). See [docs/agents/domain.md](docs/agents/domain.md).
