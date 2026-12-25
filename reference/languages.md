# Other languages

Fill the same slots with the project's own tools first. The names below are starting points: check that each is maintained, supports the project's version, and is not already covered by something installed.

| Slot | Goes in | TypeScript | Python | Rust |
|---|---|---|---|---|
| format and lint, complexity limit about 15 | `lint` | Biome or ESLint, `tsc --noEmit` | Ruff (rule C901), a type checker | rustfmt, Clippy |
| tests | `test` | Vitest | pytest | cargo test |
| import boundaries | `lint` | dependency-cruiser | import-linter | separate crates |
| mutation tests, a few pure files only | own target | StrykerJS | mutmut | cargo-mutants |
| known vulnerabilities | own target | the package manager's audit | pip-audit | cargo-audit |

- Start with `lint` and `test`. Add a slot when the project has code that needs it.
- Pin versions through the project's lockfile, and let `make check` install what is missing, so a new clone needs no setup.
- Each extra CI target goes in two places: the `target` list in `ci.yml` and `.github/gates.json`. `make check` fails if they differ.
- Several versions of the language: test them in a job or workflow of their own. The `gate` job has one version, because a second matrix key changes the names that merges are checked against.
- Keep `make check` under about a minute, because every commit waits for it. Slower gates run in CI only.
- Several languages: one `make check` that runs them all in parallel.
- No `make` on the machine (Windows): keep the same target names in the project's task runner, and change `tools/check-repo.py`, the hook and `ci.yml` to match.
