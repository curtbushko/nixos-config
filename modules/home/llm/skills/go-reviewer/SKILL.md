---
name: go-reviewer
description: Use when a Go review handoff needs revision, scope, evidence, or verdict rules.
---

# Go Review Reference

This is shared guidance, not an independent combined review or extra verdict.
Use the distinct `go-code-reviewer` and `go-test-reviewer` skills and
their templates. Follow [independent review rules](../../agent-contracts/REVIEWING.md).

Read the frozen assigned source, accepted criteria, current candidate and scoped
findings once. Preserve separate code correctness and test-effectiveness judgments,
stable finding IDs, actual evidence, Block/Advise/Escalate and honest limitations.
Use the project's supported command surface and allocated heavy-check budget.
Developer TDD is mandatory; review verifies regression detection and current GREEN,
not historical execution order. Authentic RED evidence or an independent pre-fix
replay/safe fault can establish effectiveness. Do not turn an unobserved past action
into a blocker when required behavior and regression detection are demonstrated.

In engine execution, submit the assigned typed outputs and source/scenario evidence
with `workflow submit FILE`. A negative review can complete; it cannot accept or complete the Sub-task.
Do not mutate source, branch/index or coordination, waive scopes, spawn workers,
or fabricate current evidence from a stale candidate.
