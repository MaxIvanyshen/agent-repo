---
name: agent-repo
description: Set up a repo as a software factory for agents - AGENTS.md, one `make check` gate, commit hook, CI, task and merge workflow, with an optional guard for main and language-specific tools. Use when asked to make a new or existing repo agent-native, or to add these gates to it.
---

The idea: **a rule an agent must follow is a command that fails**, not a paragraph. Everything below installs such commands, then proves they fail.

`S` below is this skill's folder. Work on a branch when the repo already has history.

## 1. Survey

Read before choosing: languages and their existing commands, `AGENTS.md`, `CLAUDE.md`, Makefile, hooks, CI, default branch, host. On GitHub also run:

    gh repo view --json visibility,defaultBranchRef,squashMergeAllowed
    gh api repos/{owner}/{repo}/branches/<main branch>/protection

A 403 that says "Upgrade" means branch protection is not available. A 404 means it is available but off.

Done when you can name every existing file that a part below would touch. The repo's own conventions win: adapt the parts to them.

## 2. Choose the parts

| Part | What it adds | Take it when |
|---|---|---|
| `core` | `AGENTS.md`, `make check`, commit hook, CI, issue and PR templates, `take-task` skill, `docs/factory.md`, dated decisions in `docs/adr/`, a check that code has no needless comments | always |
| `agents-merge` | agents merge their own green, reviewed pull requests through `merge.sh` | the user says agents may merge. Otherwise a human merges |
| `guard` | a workflow that undoes pushes to main that skipped the gates, and makes deploys wait | GitHub, and branch protection is not available. Read `reference/guard.md` first |
| `go` | golangci-lint, CRAP score, mutation tests, govulncheck | Go code. Read `reference/go.md` first |
| `go-packages` | a test that compares imports with a table in `docs/architecture.md` | Go, and package boundaries matter |

Another language: take `core` and read `reference/languages.md`. When branch protection is available, offer to turn it on instead of the guard: it blocks bad pushes, the guard only undoes them.

Ask the user one question that covers who merges, the optional parts you suggest with a reason each, and whether to turn protection on. If the repo has code, include how far the comment rule goes: existing files keep their comments and only new files follow it (suggest this), all code gets cleaned up now, or no rule. Skip what they already said.

## 3. Install

    S/scripts/install.sh <repo> core <other parts>

It copies files, keeps every file the repo already has, and lists those files and the blanks. Set `BRANCH=<name>` if the main branch is not `main`, and replace `main` in the copied documents too.

- **Files it kept:** merge the missing pieces in by hand. An existing `AGENTS.md` keeps its rules. Existing check commands become what `make check` calls. With an existing hook manager, let `make hooks` install that manager, and let its pre-commit hook run the lines of `.githooks/pre-commit`.
- **Existing CI:** it needs a job called `gate` in `ci.yml`, written like the one in `files/core`. Other jobs and version matrices go in separate jobs or workflows. `make check` says what does not fit.
- **Files hidden by `.gitignore`:** the installer lists them. Agree with the user on ignoring less, because an uncommitted rule helps nobody else.
- **Blanks (`<<FILL`):** fill them from the survey. Take invariants from the code, the docs and the user, and leave out any you would have to invent.
- **Existing workflows with the guard:** list each job in `FREE_JOBS` of `tools/check-repo.py`, unless it deploys. Deploys move behind the guard, which changes how the project ships, so ask first.
- **Existing comments:** `python3 tools/check-comments.py` lists them. List each file that keeps its comments in `EXEMPT`. Naming a folder there also exempts files added to it later, so do that only for vendored or generated code. For no rule, set `EXEMPT = [""]` and take the rule out of `AGENTS.md` and `docs/factory.md`. If the check rejects a line that a tool reads, add it to `DIRECTIVE` with a self-test case. When cleaning up, first move any rule that only a comment holds into a test, a name or a document.
- **Existing decision records:** keep their folder and naming. Set `ADR_DIR = ""` in `tools/check-repo.py` describe their format under Decisions in `AGENTS.md`, and fix the lines about decisions in `AGENTS.md` and `docs/factory.md`.
- **Old code that fails a new gate:** fix it if small. Otherwise set the limit just above today's worst value and record the number as a decision.
- **First decisions:** record what the user chose here, such as who merges and how far the comment rule goes, one file each in the format from `AGENTS.md`.

Done when `make check` passes and no blank is left.

## 4. Prove

Commit, then run:

    S/scripts/prove.sh <repo>

Then, in a throwaway copy, break each language gate once: badly formatted code, a function that is too complex, a failing test, and a surviving mutant if there are mutation tests.

Done when every line says `ok` and each language gate failed for the right reason. A gate you could not make fail is reported as not proven.

## 5. Hand over

Give a fresh agent the diff to review, and fix what it finds. Then commit, following the repo's rules.

Creating a GitHub repo, pushing, turning on protection and changing repo settings each need the user's yes. After the first push, watch CI once: a different tool version on the CI machine is the usual surprise.

Tell the user what is installed, what is not proven, and what they do now: write issues with checkable "done when" lines and mark them `ready`. Say plainly that the gates catch broken and unchecked code, not the wrong feature.
