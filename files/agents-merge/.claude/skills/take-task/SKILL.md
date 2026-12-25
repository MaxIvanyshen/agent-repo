---
name: take-task
description: Take an issue from ready to merged. Use when asked to work on, pick up or finish an issue or task.
---

1. **Contract.** Read the issue. Done when every acceptance criterion can be checked by a test or a command. If one cannot, ask in the issue and stop.
2. **Branch** from the latest `main`, named after the issue number.
3. **Build** one criterion at a time, test first.
4. **Gates.** `make check`, and the other gates in `.github/gates.json` when they apply. After three failed attempts at the same gate, stop and report what you tried.
5. **Fresh review.** Give a new agent only the issue and the diff, and ask for real problems with file and line. Done when each finding is fixed or answered with a reason. `docs/factory.md` says how deep to look, and when no review is needed. If you change code after the review, have the new diff reviewed too.
6. **Pull request** from the template, with the output that proves each criterion. If the review found something a gate could have caught, propose that gate there.
7. **Merge** it yourself if the change is still worth having: `.claude/skills/take-task/merge.sh`. It waits for CI and refuses unless every gate is green on your last commit and that commit includes the latest base branch. Merge only through it. A change to a gate or the merge rule also needs the human's approval, linked in the pull request.
8. **Check `main`.** Done when its CI run for your merge is green. If it is red, fix or revert it now.
