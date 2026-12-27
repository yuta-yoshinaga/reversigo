---
name: land-pr
description: Verify the merge gate for a PR (head SHA, completed checks, check-count floor, and reviews read). Use when checking whether a PR is ready to merge.
allowed-tools: Read, Grep, Glob, Bash
argument-hint: "<pr-number>"
---

# Land PR

Run the read-only gate and review its output:

```sh
bash .claude/skills/land-pr/scripts/merge-gate.sh <pr-number> [expected-head-sha]
```

The gate checks that the PR head matches the expected commit, no checks are pending or failing (a pending `renovate/stability-days` does not count: it is only the age of an update), and at least five checks were reported. The floor is five because this repository's expected coverage comprises Hook Tests, Backend Lint, Backend Tests, and the Go and JavaScript CodeQL checks.

Read all review comments, including inline comments, and confirm whether outdated comments were addressed:

```sh
gh pr view <pr-number> --json comments --jq '.comments[].body'
gh api repos/{owner}/{repo}/pulls/<pr-number>/comments --jq '.[]|"\(.path):\(.line // "outdated")\n\(.body)\n---"'
```

If any gate condition fails, stop and report it.

Merge only when the user has explicitly instructed you to merge this PR in the current session. Without that instruction, report the gate result and stop. The gate script itself never merges.

With the instruction, let one script wait for the gate, merge, and prove that the site runs the merge commit while an open page keeps its game:

```sh
scripts/land.sh <pr-number> <head-sha> https://reversigo-dev.onrender.com  # A pull request to develop
scripts/land.sh <pr-number> <head-sha> https://reversigo.onrender.com      # A release: develop to master
```

It needs the browser tests' packages (`cd e2e && npm ci`). `node e2e/live.js <base-url>` checks a site without a merge.
