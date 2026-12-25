#!/bin/bash
# Usage: prove.sh <repo>
# Breaks throwaway copies of a set-up repo in known ways and shows that each gate notices.
# Uses a fake GitHub and a local remote. The repo itself is only read.
set -uo pipefail
repo=$(cd "${1:?usage: prove.sh <repo>}" && pwd)
W=$(mktemp -d); trap 'rm -rf "$W"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
bad=0
want() { # name, expected (pass or fail), exit code, text that must be in the log, log
  local got=fail; [ "$3" -ne 0 ] || got=pass
  if [ "$got" = "$2" ] && grep -q -- "$4" "$5"; then echo "ok    $1"; else echo "WRONG $1 (expected $2, got $got)"; tail -3 "$5" | sed 's/^/        /'; bad=1; fi
}
[ -z "$(git -C "$repo" status --porcelain)" ] || { echo "commit first: copies are made from the last commit"; exit 1; }

# --- a fresh copy passes
git clone -q "$repo" "$W/fresh" && cd "$W/fresh" || exit 1
make check > "$W/log" 2>&1; want "a fresh copy passes make check" pass $? "" "$W/log"
{ [ -n "$(git config --local core.hooksPath)" ] || [ -f .git/hooks/pre-commit ]; } && echo "ok    make check installs the hook" || { echo "WRONG make check did not install the hook"; bad=1; }
for f in AGENTS.md .github/gates.json .claude/settings.json .claude/skills/take-task/SKILL.md; do
  [ -f "$f" ] || { echo "WRONG $f is not in the commit, is it ignored?"; bad=1; }
done

# --- each break is noticed
copy() { cd "$W" && rm -rf c; git clone -q "$repo" "$W/c"; cd "$W/c" || exit 1; }
hooked() { copy; make hooks > /dev/null 2>&1; }
rules() { { python3 tools/check-repo.py && python3 tools/check-comments.py; } > "$W/log" 2>&1; want "$1" fail $? "$2" "$W/log"; }
hooked; echo x > forgotten.txt; echo >> AGENTS.md; git add AGENTS.md; git commit -qm x > "$W/log" 2>&1; want "a forgotten file stops the commit" fail $? "forgotten.txt" "$W/log"
hooked; echo >> AGENTS.md; echo x > n; git add n; git commit -qm x > "$W/log" 2>&1; want "unstaged changes stop the commit" fail $? "unstaged" "$W/log"
copy; echo "See docs/gone.md" >> AGENTS.md; rules "a document that names a missing file" "docs/gone.md"
copy; echo 'Run `make bogus`.' >> AGENTS.md; rules "a document that names a missing command" "bogus"
copy; echo "<<""FILL: x>>" >> AGENTS.md; rules "a blank left in a template" "AGENTS.md"
copy; echo '["gate (other)"]' > .github/gates.json; rules "a gate list that differs from CI" "gates.json"
copy; sed 's/matrix.target }}$/matrix.target }} || true/' .github/workflows/ci.yml > t; mv t .github/workflows/ci.yml; rules "a gate that cannot fail" "ci.yml"
adr=$(sed -n 's/^ADR_DIR = "\(.*\)"$/\1/p' "$W/fresh/tools/check-repo.py")
if [ -n "$adr" ]; then
  copy; mkdir -p "$adr"; printf '# A\n\nStatus: accepted\n\nWhy.\n' > "$adr/a.md"; rules "a decision without a date" "$adr/a.md"
  copy; mkdir -p "$adr"; printf '# A\n\nWhy.\n' > "$adr/2026-01-02-a.md"; rules "a decision without a status" "Status line"
fi
if ! grep -q '^EXEMPT = .*""' "$W/fresh/tools/check-comments.py"; then
  copy; printf '# Prints a.\necho a\n' > agent-repo-probe.sh; rules "a comment without a reason" "agent-repo-probe.sh"
fi
if [ -f "$W/fresh/.github/workflows/guard-main.yml" ]; then
  copy; printf 'on: push\njobs:\n  ship:\n    runs-on: x\n' > .github/workflows/ship.yml; rules "a deploy that does not wait for the guard" "ship"
fi

# --- merge.sh and guard-main.sh against a fake GitHub
mkdir "$W/bin"; cat > "$W/bin/gh" <<'EOF'
#!/bin/bash
[ "$1" != issue ] || { echo "ISSUE $4" >> "$FAKE/issues"; exit; }
[ ! -f "$FAKE/down" ] || exit 1
case "$1 $2" in
  "pr view") if [[ $4 == baseRefName ]]; then echo main; else cat "$FAKE/head"; fi; exit ;;
  "pr checks") [ ! -f "$FAKE/move" ] || (cd "$FAKE/other" && git commit -q --allow-empty -m moved && git push -q origin HEAD); exit "$(cat "$FAKE/watch")" ;;
  "pr merge") echo MERGED; exit ;;
esac
file=pulls; [[ $2 != */check-runs ]] || file=runs
jq -r "$4" "$FAKE/$file"
EOF
chmod +x "$W/bin/gh"; export PATH="$W/bin:$PATH" GUARD_WAIT=0 GITHUB_REPOSITORY=o/r BRANCH=main
gates=$(cat "$W/fresh/.github/gates.json")
runs() { jq -n --argjson g "$gates" --arg last "$1" '{check_runs: ($g | to_entries | map({name: .value, conclusion: (if .key == ($g | length) - 1 then $last else "success" end)}))}' > "$FAKE/runs"; }
world() { # a local remote with main, and a clone with one more commit
  FAKE="$W/w-$1"; export FAKE; mkdir "$FAKE"; git init -q --bare -b main "$FAKE/o"; git clone -q "$FAKE/o" "$FAKE/c" 2>/dev/null; cd "$FAKE/c" || exit 1; git symbolic-ref HEAD refs/heads/main
  mkdir .github; echo "$gates" > .github/gates.json; echo good > f; git add -A; git commit -qm base; git push -q origin main; BEFORE=$(git rev-parse HEAD); export BEFORE
  runs success; echo 0 > "$FAKE/watch"; echo '[]' > "$FAKE/pulls"
}

merge="$W/fresh/.claude/skills/take-task/merge.sh"
if [ -f "$merge" ]; then
  branch() { world "$1"; git switch -qc feat; echo new > f; git commit -qam change; git push -q origin feat; git rev-parse HEAD > "$FAKE/head"; }
  m() { sh "$merge" > "$FAKE/log" 2>&1; want "merge: $1" "$2" $? "$3" "$FAKE/log"; }
  branch m1; m "all green" pass MERGED
  for c in failure cancelled skipped; do branch "m-$c"; runs $c; m "a gate is $c" fail "not every gate"; done
  branch m2; jq '.check_runs |= .[1:]' "$FAKE/runs" > "$FAKE/r"; mv "$FAKE/r" "$FAKE/runs"; m "a gate is missing" fail "not every gate"
  branch m7; jq '.check_runs += [{name: "preview", conclusion: "skipped"}]' "$FAKE/runs" > "$FAKE/r"; mv "$FAKE/r" "$FAKE/runs"; m "an unrelated job is skipped" pass MERGED
  branch m8; jq '.check_runs += [{name: "preview", conclusion: "failure"}]' "$FAKE/runs" > "$FAKE/r"; mv "$FAKE/r" "$FAKE/runs"; m "an unrelated job failed" fail "not every gate"
  branch m3; echo 1 > "$FAKE/watch"; m "CI failed" fail "check failed"
  branch m4; touch x; m "uncommitted file" fail uncommitted
  branch m5; echo other > "$FAKE/head"; m "not pushed" fail "push first"
  branch m6; git clone -q "$FAKE/o" "$FAKE/other"; touch "$FAKE/move"; m "main moved while waiting" fail "has moved"
fi

guard="$W/fresh/.github/guard-main.sh"
if [ -f "$guard" ]; then
  pushed() { world "$1"; mkdir -p .github; cp "$guard" .github/; git add -A; git commit -qm guard; BEFORE=$(git rev-parse HEAD); echo new > f; git commit -qam change; git push -q origin main; AFTER=$(git rev-parse HEAD); export AFTER; }
  pr() { jq -n --arg s "$AFTER" '[{merged_at: "x", merge_commit_sha: $s, head: {sha: "h"}}]' > "$FAKE/pulls"; }
  g() { # name, expected, text, content of f on main afterwards
    bash .github/guard-main.sh > "$FAKE/log" 2>&1; c=$?; git fetch -q; echo "f=$(git show origin/main:f)" >> "$FAKE/log"
    want "guard: $1" "$2" $c "$3" "$FAKE/log"; want "guard: $1, files after" "$2" $c "f=$4" "$FAKE/log"; }
  pushed g1; pr; g "merged green pull request" pass "every commit" new
  pushed g2; g "direct push" fail Undid good
  pushed g3; pr; runs failure; g "red pull request" fail Undid good
  pushed g4; touch "$FAKE/down"; g "GitHub does not answer" fail "Could not check" new
  pushed g5; BEFORE=$(git commit-tree "$BEFORE^{tree}" -m other); g "history rewritten" fail rewritten new
  pushed g6; BEFORE=0000000000000000000000000000000000000000; g "first push of a new repo" pass "first push" new
fi
[ $bad = 0 ] && echo "all proven" || echo "some gates do not work"
exit $bad
