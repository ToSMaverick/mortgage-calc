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

Forgejo is private; GitHub is public. The framework comparison and application
instructions remain available in this checkout without private dependencies.
