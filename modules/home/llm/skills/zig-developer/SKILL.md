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
commands or native-tool substitutes. Honor the assigned check budget, CPU/memory
estimates and project Taskfile job settings. Do not allocate host-wide
resources, persistent worker profiles or garbage collection.

Run planned expensive packaged-runtime/platform/full-system checks on the combined
revision at their specified boundary, not after every edit. Never relabel stale
results as current passes.

Read `workflow assignment`; submit clean committed source with `workflow submit FILE`.
The engine owns declared command steps; focused development checks remain required.
Judgment criteria await independent review. Report assigned outputs and concise evidence,
not command output or activity history; never edit managed records. Missing required
checks mean blocked/unavailable. Fix stable findings in a fresh assigned run and freeze
a new candidate for separate Zig code/test reviewers and triggered specialists.

No coordination writes, agents, self-approval, merge/push/deploy or Sub-task acceptance.
No `rm`, `.gitkeep`, secrets or unapproved scope/security changes. The engine
owns integration gates; cleanup retains existing authorization.
