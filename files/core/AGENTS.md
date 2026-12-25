# <<FILL: project name>>

<<FILL: one or two sentences, what it is and what it is built with>>

- When picking up an issue, use the `take-task` skill. The process around it is in `docs/factory.md`.
- Before changing a technical choice, find it in `docs/adr/`. The file names say what each one decided.

## Commands

- `make check` is the gate. Work is done when it passes. It also installs the pre-commit hook.

## Comments

Code has none by default: put the meaning into names and tests, and the reasons into an ADR. The exception is something surprising that nothing else explains. It starts with `why:`, or `shortcut:` for a known limit and when to fix it. Common lines that a tool reads, such as `//go:embed` or `-- +goose Up`, are allowed. `tools/check-comments.py` rejects the rest, including doc comments, and skips generated files. If it rejects a line some tool needs, or a string, say so in the issue instead of working around it.

## Decisions

A choice between real alternatives gets an ADR, one file per decision: `docs/adr/YYYY-MM-DD-short-title.md`, dated the day it was made.

    # What was decided

    Status: accepted

    Why, what was rejected, what it costs, and when to reconsider.

An accepted ADR keeps its text. To reverse it, write a new one and set the old status to `superseded by [title](file)`. If only a part changes, use `accepted, changed by [title](file)`.

## Invariants

<<FILL: up to 10 rules that must never break and that the code alone does not show. Prefer a test or lint rule over a line here>>

## Guardrails

When a gate fails, fix the code or the test. Changing a gate (`Makefile`, `tools/`, `.githooks`, `.github`, `.claude/settings.json`, linter config) or the merge rule (`docs/factory.md`, `take-task`) needs the human's approval first, with the reason stated.
