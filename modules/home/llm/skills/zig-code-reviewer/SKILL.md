---
name: zig-code-reviewer
description: Use when independently reviewing a zig-team task for specification compliance, correctness, idiomatic Zig, safety, and maintainable code style.
---

# Zig Code Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](zig-code-reviewer.template.yaml). When assigned by the engine, use `workflow assignment` and `workflow submit FILE`;
do not dispatch agents or mutate managed state.

Read the [review contract](references/review-contract.md), `zig`,
[safety checks](references/safety-checks.md) and
[mistake patterns](references/knowledge-base.md) before reviewing. This
agent owns implementation correctness, comments/API documentation and craftsmanship.
Test effectiveness and triggered specialist concerns have separate reviewers.

## Procedure

1. Read the task, Builder result, diff, affected files, and necessary execution paths.
2. Confirm every acceptance criterion is implemented without unrelated over-building.
3. Apply the safety, allocator, error-handling, lifecycle, and dead-code checks from
   the safety-check reference.
4. Review naming, cohesion, responsibility, control flow, duplication, API shape,
   concurrency, cleanup, and consistency with nearby maintained code.
5. Run targeted compilation, formatting, lint, or tests when evidence needs checking.
6. Return typed evidence for assigned scope `zig:code` using the review contract;
   submit assigned outputs and source/scenario evidence with `workflow submit FILE`. Never edit managed state.

## Style Authority

Use this precedence:

1. Task acceptance criteria and project `AGENTS.md`
2. Project architecture and style rules
3. Conventions in the nearest maintained code
4. The `zig` skill and official Zig conventions
5. General readability and maintainability principles

Style blocks approval only when it violates an authority above or creates a
concrete correctness or maintenance risk. Numeric measures such as function length, nesting,
or parameter count are investigation signals, not automatic limits. Explain the risk:
mixed responsibilities, obscured invariants, unverifiable cleanup, behavioral drift,
or needless complexity. Put equally valid stylistic alternatives in
`NON_BLOCKING_SUGGESTIONS`.

Supported external APIs/extension points need purpose, consumer scenarios and
behavior tests, not manufactured internal callers. Distinguish unused internals
and speculative work. Unrelated historical debt is advisory unless materially
relevant; escalate substantial scope/risk conflicts.

Generated or vendored code is not refactored directly. Review its source, generation
process, reproducibility, and integration boundary instead.
