---
name: harden-tests
description: Find and close test gaps with CRAP and mutation scores. Use when a CRAP or mutation gate fails, or when asked how good the tests are.
---

1. **Measure.** Run `make crap`, then `make mutate`. For another package, pass `MUTATE=./internal/<name>`. Pick pure packages with high coverage, because low coverage only produces `NOT COVERED`.
2. **CRAP entries.** "Complexity alone exceeds the threshold": split the function. Otherwise write tests up to the coverage it prints.
3. **Every `LIVED` mutant** gets one of three answers:
   - weak assertion: tighten the test until the mutant dies
   - real bug: fix the code
   - equivalent (cannot change behaviour): say why in your report
4. **Re-run both.** Done when each original entry is gone or explained. Report scores before and after.
