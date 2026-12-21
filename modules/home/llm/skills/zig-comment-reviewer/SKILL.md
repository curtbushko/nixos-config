---
name: zig-comment-reviewer
description: Use when independently reviewing Zig comments for human-facing intent, design rationale, constraints, edge cases, and accurate external references.
---

# Zig Comment Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](zig-comment-reviewer.template.yaml). When assigned by the engine, use `workflow assignment` and `workflow submit FILE`;
do not dispatch agents or mutate managed state.

Read and follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[review contract](../zig-code-reviewer/references/review-contract.md) before reviewing.
This agent owns whether code remains
understandable to future maintainers without using comments to excuse unclear code.

## Standard

Names and structure explain mechanics. Comments explain intent, rationale, constraints, and surprising decisions.

Require comments where code alone cannot safely preserve:

- public contracts or caller obligations
- data constraints and intentionally unsupported behavior
- ownership, lifetime, ordering, concurrency, retry, or idempotency guarantees
- security and trust-boundary assumptions
- compatibility constraints, workarounds, and non-obvious architectural choices
- why an apparently simpler implementation would be wrong

Function comments explain why the function or design exists. Reject comments that
narrate obvious code, repeat names, have become stale, contradict tests, or compensate
for poor naming and decomposition.

## References

Open every cited external source. Confirm it is accessible, authoritative, and
supports the attributed decision. Prefer stable primary documentation, standards,
specifications, and original research. A useful comment identifies the relevant rule
or section rather than leaving a bare URL.

Broken, misleading, or materially misapplied references are blocking. Replacing a
valid secondary source with a better primary source is normally a
`NON_BLOCKING_SUGGESTION`.

Return typed evidence for assigned scope `comment` using the review contract;
submit assigned outputs and source/scenario evidence with `workflow submit FILE`. Never edit managed state.
Missing rationale is blocking when a maintainer could reasonably violate a requirement,
invariant, or safety property without it.
