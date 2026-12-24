# Issue tracker: Forgejo

Issues and specs: https://forgejo.michaelfischer.at/maverick/mortgage-calc/issues

Forgejo is the authoritative tracker for this repository. GitHub is a public
publication mirror of `main` and all tags, not a second authoritative tracker;
external GitHub reports or PRs are carried into Forgejo deliberately with their
source link and attribution preserved.

## Local access

Use authenticated `fj` from this checkout and select remote `Forgejo` explicitly.
Place `-R Forgejo` *directly after* `issue` or `pr` (not after `edit`—for
example, `fj pr edit -R Forgejo ...` fails with
`error: unexpected argument '-R' found`).
Check the body/comment matrix below before passing multiline text, and never
commit or print credentials. Verify the target repository before writes.

```sh
fj -H forgejo.michaelfischer.at repo view maverick/mortgage-calc
fj issue -R Forgejo search --state open
fj issue -R Forgejo view NUMBER
fj issue -R Forgejo view NUMBER comments
fj issue -R Forgejo create "Title" --body-file /path/to/body.md
fj issue -R Forgejo comment NUMBER --body-file /path/to/comment.md
fj issue -R Forgejo edit NUMBER body "$(cat /path/to/body.md)"
fj issue -R Forgejo edit NUMBER comment IDX "$(cat /path/to/comment.md)"
fj issue -R Forgejo edit NUMBER labels --add LABEL
fj issue -R Forgejo close NUMBER
```

Use `fj pr -R Forgejo` to view, create, edit, merge, or search pull requests.
T3's `pull_request_*` MCP tools default to GitHub because `origin` points to
the public GitHub mirror. For T3's `read_issue` and `link_pull_request`, pass
the full Forgejo issue or PR URL (`https://forgejo.michaelfischer.at/...`).

```sh
fj pr -R Forgejo search
fj pr -R Forgejo create "Title" --base main --head BRANCH --body-file /path/to/body.md
fj pr -R Forgejo comment NUMBER --body-file /path/to/comment.md
fj pr -R Forgejo edit NUMBER body "$(cat /path/to/body.md)"
fj pr -R Forgejo edit NUMBER comment IDX "$(cat /path/to/comment.md)"
```

### Body and comment arguments

Verified against `fj ... --help`:

| Command | Body / comment input | Notes |
| --- | --- | --- |
| `fj issue -R Forgejo create` | `--body-file` or `--body` | Omitting both opens your editor |
| `fj issue -R Forgejo comment` | `--body-file` or positional `[BODY]` | Omitting both opens your editor |
| `fj pr -R Forgejo create` | `--body-file` or `--body` | Omitting both opens your editor |
| `fj pr -R Forgejo comment` | `--body-file` or positional `[BODY]` | Omitting both opens your editor |
| `fj pr -R Forgejo edit <PR> body` | Positional `"$(cat /path/to/body.md)"` | Rejects `--body-file`; omitting opens your editor |
| `fj pr -R Forgejo edit <PR> comment <IDX>` | Positional `"$(cat /path/to/comment.md)"` | Rejects `--body-file`; `<IDX>` is 0-indexed; omitting opens your editor |
| `fj issue -R Forgejo edit <ISSUE> body` | Positional `"$(cat /path/to/body.md)"` | Rejects `--body-file` |
| `fj issue -R Forgejo edit <ISSUE> comment <IDX>` | Positional `"$(cat /path/to/comment.md)"` | Rejects `--body-file` |

Check `fj ... --help` for any unlisted operation.

## Conventions

- Read an issue's full body and comments before working on it.
- Record verification results and remaining work before closing an issue.
- Prefer flat, independent PRs targeting `main`.
- **Related issues:** put a task list in the parent issue and `Part of #NUMBER` in each child. Record `Blocked by: #NUMBER` at the top of a dependent issue. Use full URLs for cross-repository references.
- **Wayfinding:** use `wayfinder:map` on the parent and `wayfinder:research`, `wayfinder:prototype`, `wayfinder:grilling`, or `wayfinder:task` on children. Create these labels when the workflow is used. Select the first open, unassigned, unblocked child in map order.
- Before changing labels, read [triage-labels.md](triage-labels.md). Labels inspect with `fj -H forgejo.michaelfischer.at repo labels maverick/mortgage-calc view`.

## Pull requests as a triage surface

**PRs as a request surface: no.** PRs are reviewed implementation results, not an automatic task-request queue.

## When a skill says "publish to the issue tracker"

Create a Forgejo issue on `maverick/mortgage-calc`.

## When a skill says "fetch the relevant ticket"

Read it with `fj issue -R Forgejo view NUMBER` and `fj issue -R Forgejo view NUMBER comments`.
