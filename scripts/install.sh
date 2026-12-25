#!/bin/bash
# Usage: install.sh <repo> core [agents-merge] [guard] [go] [go-packages]
# Copies the chosen parts. Never overwrites a file of the repo: it lists those to merge by hand.
# BRANCH=<name> if the main branch is not called main.
set -euo pipefail
src=$(cd "$(dirname "$0")/../files" && pwd)
repo=$(cd "${1:?usage: install.sh <repo> core [agents-merge] [guard] [go] [go-packages]}" && pwd); shift
branch=${BRANCH:-main}
cd "$repo"
[ "$(git rev-parse --show-toplevel)" = "$(pwd -P)" ] || { echo "$repo is not the top folder of a git repo"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "commit or stash your changes first, so this can be undone"; exit 1; }
for part in "$@"; do [ -d "$src/$part" ] || { echo "unknown part: $part"; exit 1; }; done

# A linked folder would put our files outside the repo.
for part in "$@"; do
  while IFS= read -r dir; do
    [ ! -L "$dir" ] || { echo "$dir is a symlink, nothing was copied. Install by hand or replace the link."; exit 1; }
  done < <(cd "$src/$part" && find . -mindepth 1 -type d | sed 's|^\./||')
done

copied=() ; kept=()
# Specific parts first: their version of a file replaces the one in core.
for part in agents-merge guard go-packages go core; do
  [[ " $* " == *" $part "* ]] || continue
  while IFS= read -r file; do
    [[ " ${copied[*]-} ${kept[*]-} " != *" $file "* ]] || continue
    if [ -e "$file" ] || [ -L "$file" ]; then kept+=("$file"); continue; fi
    mkdir -p "$(dirname "$file")"
    cp -p "$src/$part/$file" "$file"
    copied+=("$file")
  done < <(cd "$src/$part" && find . -type f ! -name .DS_Store ! -path '*/__pycache__/*' | sed 's|^\./||' | sort)
done
was_copied() { [[ " ${copied[*]-} " == *" $1 "* ]]; }

ci=.github/workflows/ci.yml guard=.github/workflows/guard-main.yml
edit() { sed "$1" "$2" > "$2.tmp" && mv "$2.tmp" "$2"; }
if [[ " $* " == *" guard "* ]] && was_copied $ci; then # the guard runs CI on main, after itself
  edit 's/^  push: .*/  workflow_call: # guard-main runs it on the main branch, after the guard/' $ci
fi
for f in $ci $guard; do ! was_copied $f || edit "s|branches: \[main\]|branches: [$branch]|" $f; done

ignore=(.claude/worktrees/ .claude/settings.local.json)
[[ " $* " != *" go "* ]] || ignore+=(/bin/ /cover.out /mutation.json)
[ ! -s .gitignore ] || [ -z "$(tail -c1 .gitignore)" ] || echo >> .gitignore
for line in "${ignore[@]}"; do grep -qxF -- "$line" .gitignore 2>/dev/null || echo "$line" >> .gitignore; done

echo "copied ${#copied[@]} files"
if [ ${#kept[@]} -gt 0 ]; then
  echo "already there, merge by hand from $src:"; printf '  %s\n' "${kept[@]}"
fi
hidden=$([ ${#copied[@]} -eq 0 ] || git check-ignore -- "${copied[@]}" || true)
if [ -n "$hidden" ]; then
  echo "WARNING: .gitignore hides these, so they would never be committed. Change .gitignore first:"; echo "$hidden" | sed 's/^/  /'
fi
echo "blanks to fill in:"; for f in "${copied[@]-}"; do [ -z "$f" ] || [ "$f" = tools/check-repo.py ] || grep -Hno '<<FILL.*' "$f" || true; done
[ -z "$hidden" ]
