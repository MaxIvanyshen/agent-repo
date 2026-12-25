---
name: take-task
description: Take an issue from ready to a reviewed pull request. Use when asked to work on, pick up or finish an issue or task.
---

1. **Contract.** Read the issue. Done when every acceptance criterion can be checked by a test or a command. If one cannot, ask in the issue and stop.
2. **Branch** from the latest `main`, named after the issue number.
3. **Build** one criterion at a time, test first.
4. **Gates.** `make check`, and the other gates in `.github/gates.json` when they apply. After three failed attempts at the same gate, stop and report what you tried.
5. **Fresh review.** Give a new agent only the issue and the diff, and ask for real problems with file and line. Done when each finding is fixed or answered with a reason. `docs/factory.md` says how deep to look, and when no review is needed. If you change code after the review, have the new diff reviewed too.
6. **Pull request** from the template, with the output that proves each criterion. If the review found something a gate could have caught, propose that gate there.
7. **Hand over.** Done when CI is green and the human has the link. A human merges.
