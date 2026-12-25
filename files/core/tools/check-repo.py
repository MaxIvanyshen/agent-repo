#!/usr/bin/env python3
"""Fails when the documents, workflows and gate list that agents rely on do not match the repo.

Standard library only. `--self-test` checks the workflow rule against known good and bad cases.
"""
import datetime
import json
import os
import re
import subprocess
import sys

# why: "file job" pairs that may run without waiting for the guard and the gates. Only used
# when guard-main.yml exists. Never add a job that deploys or holds secrets.
FREE_JOBS = {"ci.yml gate", "guard-main.yml guard", "guard-main.yml gate"}

# why: a repo that already names its decisions another way sets this to "", which turns the check off.
ADR_DIR = "docs/adr"
ADR_START = re.compile(r"# .+\n\nStatus: (accepted|superseded by \[.+\]\(.+\.md\))(, changed by \[.+\]\(.+\.md\))?\n\n\S")

BLANK = "<<" + "FILL"
WORKFLOWS = ".github/workflows/"


def split_jobs(text):
    """Returns ({job: text}, problems). Accepts one plain way of writing jobs, so nothing hides in another YAML form."""
    _, found, body = ("\n" + text).partition("\njobs:\n")
    if not found:
        return {}, ["write jobs: on a line of its own"]
    jobs, problems, job = {}, [], None
    for line in body.splitlines():
        plain = line.rstrip()
        if not plain or plain.lstrip().startswith("#"):
            continue
        name = re.fullmatch(r"  ([A-Za-z_][\w-]*):", plain)
        if name:
            job = name[1]
            jobs[job] = ""
        elif job is None or not line.startswith("    "):
            problems.append(f"write each job as a two-space indented name: {plain}")
        else:
            if not jobs[job] and line.startswith("     "):
                problems.append(f"indent the keys of {job} by four spaces")
            jobs[job] += plain + "\n"
    return jobs, problems


def job_problems(file, text):
    """Lists the jobs that could run before the main branch is known to be good."""
    jobs, problems = split_jobs(text)
    for job, body in jobs.items():
        if f"{file} {job}" in FREE_JOBS:
            # why: on a job, not a step, these can make a failed guard or gate count as passed.
            if re.search(r"""(?m)^    ["']?(if|continue-on-error)["']?\s*:""", body):
                problems.append(f"{job} must not have its own if or continue-on-error")
            continue
        needs = re.search(r"(?m)^    needs: \[([\w, -]+)\]$", body)
        waits = set(needs[1].replace(" ", "").split(",")) if needs else set()
        if file != "guard-main.yml" or not {"guard", "gate"} <= waits:
            problems.append(f"{job} must be in guard-main.yml with needs: [guard, gate], or be listed in FREE_JOBS")
        elif re.search(r"""(?m)^    ["']?(if|continue-on-error)["']?\s*:""", body):
            problems.append(f"{job} must not have its own if or continue-on-error")
    return problems


def ci_problems(text, guarded):
    """The names in gates.json hold only if CI is written the expected way, and a gate must be able to fail."""
    head, body = text.partition("\njobs:\n")[0], split_jobs(text)[0].get("gate", "")
    events = set(re.findall(r"(?m)^  (\w+):", head))
    problems = []
    if "pull_request" not in events:
        problems.append("must run on pull_request:, written on a line of its own under on:")
    if guarded and ("workflow_call" not in events or "push" in events):
        problems.append("must have workflow_call: and no push:, because guard-main.yml runs it on the main branch")
    if not body:
        return problems + ["must have a job called gate"]
    if re.search(r"(?m)^    name:", body):
        problems.append("gate must not have a name:, the merge checks look for its default name")
    matrix = re.search(r"(?m)^( +)matrix:\n((?:\1 .*\n)+)", body)
    keys = re.findall(rf"(?m)^{matrix[1]}  ([\w-]+):", matrix[2]) if matrix else []
    if keys != ["target"]:
        problems.append(f"gate must have a matrix with target only, not {keys}: other keys change the check names")
    step = re.search(r"(?m)^      - run: make \$\{\{ matrix\.target \}\}\n((?:        .*\n)*)", body)
    if not step or re.search(r"(?m)^        if:", step[1]) or "continue-on-error" in body:
        problems.append("gate must have the step `- run: make ${{ matrix.target }}` exactly, without if or continue-on-error")
    return problems


def doc_problems(path, text, targets):
    found = []
    text = re.sub(r"https?://[^\s)>]+", "", text)
    for link in re.findall(r"\bdocs/(?!adr/YYYY)[\w/-]+\.md", text):
        if not os.path.exists(link) and not os.path.exists(os.path.join(os.path.dirname(path), link)):
            found.append(f"mentions {link}, which does not exist")
    for link in re.findall(r"\]\(([^):#]+\.md)", text):
        if not os.path.exists(os.path.join(os.path.dirname(path), link)):
            found.append(f"links to {link}, which does not exist")
    for target in re.findall(r"`make ([a-z][\w-]*)", text):
        if target not in targets:
            found.append(f"mentions `make {target}`, which is not in the Makefile")
    return found


def gate_problems(gates, ci):
    """gates.json is what merges are checked against, so it must name exactly what CI runs."""
    matrix = re.search(r"(?m)^ +target: \[([^\]]*)\]", split_jobs(ci)[0].get("gate", ""))
    runs = {f"gate ({t.strip()})" for t in matrix[1].split(",")} if matrix else set()
    if not gates or set(gates) != runs:
        return [f"lists {sorted(gates)}, but ci.yml runs {sorted(runs)}"]
    return []


def adr_problems(path, text, adr_dir):
    """Decisions are dated, so a folder listing reads as history, and state whether they still hold."""
    folder, name = os.path.split(path)
    if not adr_dir or folder != adr_dir or not name.endswith(".md"):
        return []
    found = []
    day = re.fullmatch(r"(\d{4}-\d{2}-\d{2})(-[a-z0-9]+)+\.md", name)
    try:
        datetime.date.fromisoformat(day[1] if day else "")
    except ValueError:
        found.append("name it YYYY-MM-DD-short-title.md")
    if not ADR_START.match(text):
        found.append("start with a title, then a Status line, then the reasons")
    return found


def read(path):
    with open(path, encoding="utf-8", errors="replace") as f:
        return f.read()


def check():
    os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
    # why: quotepath off, or git would escape names that are not ASCII
    listed = subprocess.run(["git", "-c", "core.quotepath=off", "ls-files", "-co", "--exclude-standard"], check=True, capture_output=True, text=True)
    files = [f for f in listed.stdout.splitlines() if os.path.isfile(f)]
    targets = set(re.findall(r"(?m)^([\w-]+):(?!=)", read("Makefile")))
    guarded = os.path.exists(WORKFLOWS + "guard-main.yml")
    problems = []
    for path in files:
        text = read(path)
        if BLANK in text:
            problems.append(f"{path}: a template blank is not filled in ({BLANK})")
        if path in ("AGENTS.md", "CLAUDE.md", "README.md") or path.startswith(("docs/", ".claude/skills/")) and path.endswith(".md"):
            problems += [f"{path}: {p}" for p in doc_problems(path, text, targets)]
        problems += [f"{path}: {p}" for p in adr_problems(path, text, ADR_DIR)]
        if guarded and path.startswith(WORKFLOWS) and path.endswith((".yml", ".yaml")):
            problems += [f"{path}: {p}" for p in job_problems(os.path.basename(path), text)]
    ci = read(WORKFLOWS + "ci.yml")
    problems += [f"{WORKFLOWS}ci.yml: {p}" for p in ci_problems(ci, guarded)]
    problems += [f".github/gates.json: {p}" for p in gate_problems(json.loads(read(".github/gates.json")), ci)]
    return problems


def self_test():
    deploy = "on: push\njobs:\n  deploy:\n    runs-on: x\n"
    waits = "    needs: [guard, gate]\n"
    guard, ci = "guard-main.yml", "ci.yml"
    cases = [
        ("waits for both", guard, deploy + waits, True),
        ("known job", ci, "jobs:\n  gate:\n    runs-on: x\n", True),
        ("cleanup step", guard, deploy + waits + "    steps:\n      - if: always()\n        run: x\n", True),
        ("waits for nothing", guard, deploy, False),
        ("waits for the guard only", guard, deploy + "    needs: [guard]\n", False),
        ("other workflow", "deploy.yml", deploy + waits, False),
        ("known name in another workflow", "deploy.yml", "jobs:\n  gate:\n    runs-on: x\n", False),
        ("runs after a failure", guard, deploy + waits + "    if: always()\n", False),
        ("negated condition", guard, deploy + waits + "    if: ${{ !Success() }}\n", False),
        ("gate that cannot fail", ci, "jobs:\n  gate:\n    continue-on-error: true\n", False),
        ("deeper indent", ci, "jobs:\n  gate:\n      runs-on: x\n      continue-on-error: true\n", False),
        ("needs in a comment", guard, deploy + "    # needs: [guard, gate]\n", False),
        ("needs inside a step", guard, deploy + "    steps:\n      - run: |\n          needs: [guard, gate]\n", False),
        ("second job", ci, "jobs:\n  gate:\n    runs-on: x\n  deploy:\n    runs-on: x\n", False),
        ("quoted name", ci, 'jobs:\n  gate:\n    runs-on: x\n  "deploy":\n    runs-on: x\n', False),
        ("job on one line", ci, "jobs:\n  gate:\n    runs-on: x\n  deploy: { runs-on: x }\n", False),
        ("jobs on one line", ci, "jobs: { deploy: { runs-on: x } }\n", False),
    ]
    failed = [f"self-test: {name}" for name, file, text, ok in cases if (not job_problems(file, text)) != ok]
    run = "      - run: make ${{ matrix.target }}\n"
    good = "on:\n  pull_request:\njobs:\n  gate:\n    strategy:\n      matrix:\n        target: [check]\n    steps:\n" + run
    called = good.replace("on:\n", "on:\n  workflow_call:\n")
    ci_cases = [
        ("plain CI", good, False, True),
        ("CI called by the guard", called, True, True),
        ("guard without workflow_call", good, True, False),
        ("guard and push", called.replace("on:\n", "on:\n  push:\n"), True, False),
        ("events on one line", good.replace("on:\n  pull_request:\n", "on: [push, pull_request]\n"), False, False),
        ("second matrix key", good.replace("        target:", "        node: [20, 22]\n        target:"), False, False),
        ("named gate", good.replace("    strategy:", "    name: Gate\n    strategy:"), False, False),
        ("gate that ignores failure", good.replace("target }}\n", "target }} || true\n"), False, False),
        ("gate step with a condition", good + "        if: false\n", False, False),
        ("gate step that may fail", good + "        continue-on-error: true\n", False, False),
    ]
    failed += [f"self-test: {name}" for name, text, guarded, ok in ci_cases if (not ci_problems(text, guarded)) != ok]
    other = called.replace("jobs:\n", "jobs:\n  build:\n    strategy:\n      matrix:\n        target: [linux]\n")
    failed += ["self-test: target matrix in another job"] if gate_problems(["gate (check)"], other) else []
    adr = "# A\n\nStatus: accepted\n\nWhy.\n"
    adr_cases = [
        ("dated decision", "docs/adr/2026-01-02-a.md", adr, "docs/adr", True),
        ("replaced decision", "docs/adr/2026-01-02-a.md", adr.replace("accepted", "superseded by [B](2026-01-03-b.md)"), "docs/adr", True),
        ("decision without a date", "docs/adr/a.md", adr, "docs/adr", False),
        ("impossible date", "docs/adr/2026-13-02-a.md", adr, "docs/adr", False),
        ("decision without a status", "docs/adr/2026-01-02-a.md", "# A\n\nWhy.\n", "docs/adr", False),
        ("ordinary document", "README.md", "Hi\n", "docs/adr", True),
        ("check turned off", "README.md", "Hi\n", "", True),
        ("numbered decision, check turned off", "docs/adr/0001-a.md", "Hi\n", "", True),
    ]
    failed += [f"self-test: {name}" for name, path, text, folder, ok in adr_cases if (not adr_problems(path, text, folder)) != ok]
    docs = "Read https://example.com/docs/guide.md first.\n\n    make sure Node is installed\n"
    return failed + (["self-test: ordinary README"] if doc_problems("README.md", docs, set()) else [])


if __name__ == "__main__":
    problems = self_test() + ([] if "--self-test" in sys.argv else check())
    print("\n".join(problems) or "repo rules: ok")
    sys.exit(1 if problems else 0)
