# The guard for main

`guard-main` runs after each push to the main branch. Unless every new commit came from a merged pull request with all gates in `.github/gates.json` green, it restores the files with a new commit and opens an issue. Then CI runs, then any deploy job.

It is a stand-in for branch protection, which on GitHub needs a public repo or a paid plan (students get Pro free). Prefer protection when it is available.

## What it cannot do

Tell the user before installing, and keep this list in `docs/factory.md`:

- main is wrong for a few minutes before the undo
- a commit message with `[skip ci]`, or a push that edits the guard or `gates.json`, gets past it
- rewritten history and GitHub outages only open an issue
- if a bad push was not undone, the next good merge deploys it too
- a merge that GitHub links to its pull request only after about 95 seconds would be undone by mistake

So: branch protection before anything deploys automatically to real users.

## Fits

- Squash merges or merge commits. Rebase merges put several commits on main and only the last is linked to the pull request, so the guard would undo them.
- A bot or release job that pushes to main directly gets undone. Change it to open a pull request, or do not install the guard.
- Its job needs write access to code and issues. An organization can forbid that, so check the first run.

## Installing

- CI on main runs through `guard-main.yml`, so `ci.yml` has `workflow_call` instead of `push`. The installer does this for its own `ci.yml`. For an existing one, do it by hand, and keep the job name `gate` with a `target` matrix so the names in `gates.json` stay true.
- A deploy is a job in `guard-main.yml` with `needs: [guard, gate]`. `tools/check-repo.py` rejects any other place.

## Live test

Once pushed, prove it on GitHub without touching main. This creates branches and an issue, so get the user's yes:

1. Create a branch whose `guard-main.yml` watches that branch, with `[skip ci]` in the commit message. Push it.
2. Push one more ordinary commit directly. Within about three minutes the guard adds an undo commit and opens an issue.
3. Delete the branch and close the issue.

Then check that the guard left the first real merge alone: its log says "every commit came from a green pull request".
