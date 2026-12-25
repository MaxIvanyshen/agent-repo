# agent-repo

A skill for coding agents, such as Claude Code. It sets up a new or existing repo so agents can work in it safely.

The idea: a rule an agent must follow is a command that fails, not a paragraph. The skill installs those commands, then breaks throwaway copies of your repo to prove that each one fails when it should.

## Install

    npx skills add MaxIvanyshen/agent-repo

Or clone it into your skills folder:

    git clone https://github.com/MaxIvanyshen/agent-repo ~/.claude/skills/agent-repo

Then open a repo and type `/agent-repo`, or ask to make the repo agent-native.

## What it sets up

| Part | What you get | When |
|---|---|---|
| core | `AGENTS.md`, one `make check` command, commit hook, CI, issue and pull request templates, a task workflow, dated decision records (ADRs), no comments in code unless they give a reason | always, any language |
| agents-merge | a script that lets agents merge only fully green, up-to-date pull requests | you want agents to merge |
| guard | a workflow that undoes pushes to main that skipped the checks, and makes deploys wait | GitHub, without branch protection |
| go | golangci-lint, CRAP score, mutation tests, govulncheck | Go code |
| go-packages | a test that compares imports with a table in your architecture document | Go, when package boundaries matter |

For TypeScript, Python and Rust there is a list of tools to start from, not a ready setup.

It asks which parts you want, keeps every file you already have, and asks before it pushes or changes settings.

## Needs

`git`, `make`, `bash` and Python 3. The GitHub parts need `gh`, the proof script needs `jq`, and the Go parts need Go. macOS or Linux.

## Limits

- The comment check covers Go, Rust, TypeScript, JavaScript, Python, SQL, CSS, HTML, shell, YAML, TOML, Makefiles and Dockerfiles. It uses patterns, not full parsers, so odd quoting can fool it. In an existing repo you choose which files keep their comments.
- The checks catch broken and unchecked code. They do not catch the wrong feature built correctly.
- The guard undoes a bad push, it cannot block one. Use branch protection if you have it. The full list is in [reference/guard.md](reference/guard.md).

## License

MIT
