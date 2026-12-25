# <<FILL: project name>>

<<FILL: one or two sentences, what it is and what it is built with>>

- When picking up an issue, use the `take-task` skill. The process around it is in `docs/factory.md`.
- Before changing an earlier technical choice, read `docs/decisions.md`, and add an entry when you make a new one.

## Commands

- `make check` is the gate. Work is done when it passes. It also installs the pre-commit hook.

## Invariants

<<FILL: up to 10 rules that must never break and that the code alone does not show. Prefer a test or lint rule over a line here>>

## Guardrails

When a gate fails, fix the code or the test. Changing a gate (`Makefile`, `tools/`, `.githooks`, `.github`, `.claude/settings.json`, linter config) or the merge rule (`docs/factory.md`, `take-task`) needs the human's approval first, with the reason stated.
