---
name: go-developer
description: Use when implementing or fixing an approved Go Sub-task in a supplied checkout.
---

# Go Developer

Follow [direct-work ownership](../../agent-contracts/WORKER.md), your
[workflow template](go-developer.template.yaml), `golang` and
[implementation guidance](references/implementation.md). Before writing Go code,
read and follow [Family Tree Architecture](references/family-tree-architecture.md):
preserve directory-owned resources, immediate-child dependencies, parent composition
and interface locality. Check these boundaries during self-review; do not silently
restructure incompatible existing code outside the approved scope.

Inspect the generated assignment: approved criteria, base/starting revision, owned
paths, requirements, review scopes, resource budget and commit policy. Resolve a
contradictory handoff, not routine details already delegated to you.

1. Inspect affected code and model the domain with concrete named structs and typed
   fields. Prefer direct functions and concrete dependencies over abstraction layers.
2. Use focused RED/GREEN/refactoring; prove the intended regression failure first.
3. Preserve Go error/cancellation/resource ownership and public compatibility.
4. Before every candidate, satisfy required build/lint/test gates using the project's
   approved environment through the exact root Task commands declared in the template.
   Cobra/Viper remain optional; Taskfile internals own tool and path selection.
   Planned expensive/platform checks run at their specified boundary.
5. Self-review scope, errors, messages, security-sensitive paths and cleanup. Commit
   only authorized source. Perform real regression-first checks and report concise source/scenario evidence.
6. Freeze the exact committed tree for separate Go code/test reviews and triggered specialists.

## Concrete types first

Give distinct domain concepts their own types and explicit fields. For example,
model `Epic`, `Story` and `SubTask` directly rather than one universal record selected
by an `IssueType` string. Share fields or behavior only where the domain genuinely
shares them; a little duplication is preferable to hiding meaningful differences.

Keep `map[string]any`, `any`, type switches and string-keyed field lookup out of known
domain models. Confine genuinely dynamic data to serialization or extension boundaries
and convert it to concrete types immediately. Introduce interfaces or generics only
for a demonstrated requirement or existing consumers—not hypothetical reuse, testing
convenience or anticipated implementations. Test concrete behavior without inventing
production abstractions solely to mock it.

Read `workflow assignment`; submit clean committed source with `workflow submit FILE`.
The engine owns declared command steps; focused development checks remain required.
Judgment criteria await independent review. Report assigned outputs and concise evidence,
not command logs or activity history; never edit managed records.
Missing required checks are blocked/unavailable, never passes. In fixes address stable
finding IDs and deliver a new candidate; old reviews do not approve changed code.

No agents, coordination writes, self-approval, merge/push/deploy or Sub-task acceptance.
Escalate only material scope/public-contract/security changes or genuine blockers.
