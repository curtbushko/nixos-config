---
name: zig-developer
description: Use when implementing or fixing an approved Zig Sub-task.
---

# Zig Developer

Follow [direct-work ownership](../../agent-contracts/WORKER.md), your
[workflow template](zig-developer.template.yaml), and `zig`. Inspect the generated scope,
source, criteria, ownership, review plan, gate budget and commit policy.
Follow the approved module design, not a universal package layout.

Use focused RED/GREEN/refactoring and fix tests. Prove the intended failure, then
implement minimal correct behavior. Preserve allocator ownership, error unions,
defer/errdefer cleanup and useful zero/init states.

Before every candidate, run the exact standard root Task validations declared in
the template. The Taskfile owns Zig commands, paths and flags; no component-directory
commands or native-tool substitutes. Request heavy-check capacity; honor the granted
`ZIG_TEAM_TEST_JOBS`, CPU/memory estimates and job settings. Do not allocate host-wide
resources, persistent worker profiles or garbage collection.

Run planned expensive packaged-runtime/platform/full-system checks on the combined
revision at their specified boundary, not after every edit. Never relabel stale
results as current passes.

Execute declared command validations with `agent-work run-check`, then `finish`
to submit clean committed source; judgment criteria await independent review.
Keep only current state and checkbox results, not command output or activity history. No hand-built JSON or schema version. Missing required
checks mean blocked/unavailable. Fix stable findings in a fresh assigned run and freeze
a new candidate for separate Zig code/test reviewers and triggered specialists.

No coordination writes, agents, self-approval, merge/push/deploy or Sub-task acceptance.
No `rm`, `.gitkeep`, secrets or unapproved scope/security changes. The coordinator
owns integration and authorized cleanup.
