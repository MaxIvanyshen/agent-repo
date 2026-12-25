#!/bin/sh
# Merges the current branch's pull request, only if this exact commit passed every gate.
# The gates are listed in .github/gates.json.
set -eu
stop() { echo "not merged: $1"; exit 1; }
up_to_date() {
  git fetch -q origin "$base"
  git merge-base --is-ancestor "origin/$base" "$sha" || stop "$base has moved, merge origin/$base into this branch, push, run again"
}

[ -z "$(git status --porcelain)" ] || stop "uncommitted files"
sha=$(git rev-parse HEAD)
[ "$(gh pr view --json headRefOid --jq .headRefOid)" = "$sha" ] || stop "the pull request is not at your last commit, push first"
base=$(gh pr view --json baseRefName --jq .baseRefName)
gates=$(cat "$(git rev-parse --show-toplevel)/.github/gates.json")
up_to_date

gh pr checks --watch --fail-fast || stop "a check failed or has not started"
# gh also accepts cancelled, skipped and missing checks. The gates must be green, other jobs may be skipped.
gh api "repos/{owner}/{repo}/commits/$sha/check-runs" --jq "$gates"' as $gates
  | (.check_runs | map(select(.conclusion == "success").name)) as $green
  | ($gates != [] and $gates - $green == [])
    and all(.check_runs[]; .conclusion == "success"
      or (.conclusion == "skipped" or .conclusion == "neutral") and ([.name] - $gates != []))' | grep -qx true || stop "not every gate is green on $sha"

up_to_date # again, it may have moved while CI ran
gh pr merge --squash --match-head-commit "$sha"
# gh's --delete-branch switches to the base branch, which fails when another worktree has it.
git push -q origin --delete "$(git branch --show-current)" || echo "merged, but the remote branch was not deleted"
