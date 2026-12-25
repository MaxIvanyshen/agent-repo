#!/bin/bash
# Undoes a push to main that did not come from a merged pull request with every gate green.
# Runs after the push, for repos without branch protection. The gates are in .github/gates.json.
# The undo is a new commit, so nothing is lost from history.
set -euo pipefail
: "${BEFORE:?}" "${AFTER:?}" "${BRANCH:?}" "${GITHUB_REPOSITORY:?}"

report() { # title, text
  echo "$1: $2"
  gh issue create --title "$1" --body "$2" || echo "could not open an issue"
  exit 1
}

[[ $BEFORE =~ [^0] ]] || { echo "first push of $BRANCH, nothing to compare with"; exit 0; }
gates=$(cat "$(dirname "$0")/gates.json")

# Prints why a commit is not allowed, or nothing. Fails if GitHub cannot be asked.
problem() {
  local head="" green
  for wait in 0 5 10 20 60; do # GitHub links a new merge to its pull request with a delay
    sleep "${GUARD_WAIT:-$wait}"
    head=$(gh api "repos/$GITHUB_REPOSITORY/commits/$1/pulls" \
      --jq "map(select(.merged_at != null and .merge_commit_sha == \"$1\"))[0].head.sha // empty") || return 1
    [ -z "$head" ] || break
  done
  [ -n "$head" ] || { echo "it did not come from a merged pull request"; return; }
  green=$(gh api "repos/$GITHUB_REPOSITORY/commits/$head/check-runs" --jq "$gates"' as $gates
    | [.check_runs[] | select(.name | IN($gates[]))] as $runs
    | ($gates != [] and $gates - ($runs | map(.name)) == []) and all($runs[]; .conclusion == "success")') || return 1
  [ "$green" = true ] || echo "its pull request was merged without every gate green"
}

git merge-base --is-ancestor "$BEFORE" "$AFTER" ||
  report "History of $BRANCH was rewritten" "It moved from $BEFORE to $AFTER. Nothing was changed automatically, a person has to look."

bad=""
for commit in $(git rev-list --first-parent "$BEFORE..$AFTER"); do
  why=$(problem "$commit") || report "Could not check a push to $BRANCH" "GitHub did not answer for $commit. Nothing was undone."
  # One bad commit is enough. Checking on could take longer than the job may run.
  [ -z "$why" ] || { bad="$commit: $why"; break; }
done
[ -n "$bad" ] || { echo "every commit came from a green pull request"; exit 0; }

# Same files as before the push. The push below is refused if the branch has moved on.
undo=$(git commit-tree "$BEFORE^{tree}" -p "$AFTER" -m "revert: undo a push that skipped the gates" -m "$bad")
if git push origin "$undo:refs/heads/$BRANCH"; then
  report "Undid a push to $BRANCH that skipped the gates" "$bad
To bring the work back: on a new branch, git revert $undo, then open a pull request. Merging the old branch again would not restore it."
fi
report "A push to $BRANCH skipped the gates and could not be undone" "$bad
$BRANCH has probably moved on. Revert it through a pull request, a direct push would be undone."
