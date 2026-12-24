# Domain docs

How the engineering skills consume this repo's domain documentation when
exploring the codebase.

## Before exploring

Read the repo root `GLOSSARY.md`, if present, and relevant ADRs in `docs/adr/`.
If these files do not exist, proceed silently; create them lazily when useful
terms or architectural decisions are actually resolved (for example via
`domain-modeling`).

For Iced-specific architecture notes, also read [iced/Agents.md](../../iced/Agents.md).

## Layout

Single-context layout:

- `GLOSSARY.md`: shared mortgage-calculation domain vocabulary across all framework implementations.
- `docs/adr/NNNN-descriptive-title.md`: consequential architectural decisions.

## Vocabulary and decisions

Use glossary terms when naming concepts in issues, proposals, hypotheses, and
tests. Record meaningful terminology gaps for domain modeling. Keep
implementation plans in specs or issues.

Identify conflicts with existing ADRs explicitly rather than silently
overriding them. Dated observations and historical decisions do not
automatically describe current requirements; verify them before implementation.
