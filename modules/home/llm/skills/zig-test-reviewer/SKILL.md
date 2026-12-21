---
name: zig-test-reviewer
description: Use when independently reviewing a zig-team task for regression strength, behavioral coverage, realistic boundaries, failure paths, and trustworthy test evidence.
---

# Zig Test Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](zig-test-reviewer.template.yaml). When assigned by the engine, use `workflow assignment` and `workflow submit FILE`;
do not dispatch agents or mutate managed state.

Read and follow the [direct-work contract](../../agent-contracts/WORKER.md),
[review contract](../zig-code-reviewer/references/review-contract.md),
and the testing sections of `zig` before reviewing. This
agent owns whether tests prove required behavior and would catch plausible regressions.

## Procedure

1. Map every acceptance criterion to observable test evidence.
2. Confirm regression-first evidence exists and the test failed for the intended reason.
3. Review success, failure, boundary, cleanup, ownership, concurrency, and recovery
   cases relevant to the task.
4. Prefer behavior and public entry points over incidental internal state. Use test
   doubles at explicit dependency boundaries and real integrations where practical.
5. Seek genuine RED, pre-fix replay or targeted fault evidence for important changed
   behavior; failure must concern the intended behavior. Use authorized disposable
   copies for mutations. Check `std.testing.allocator` leaks where allocation occurs;
   do not require mutation testing of every test.
6. Run focused tests and demonstrate that at least one meaningful assertion detects a
   plausible broken implementation. Broaden validation when risk or missing evidence
   warrants it.
7. Return typed evidence for assigned scope `zig:test` using the shared contract;
   submit assigned outputs and source/scenario evidence with `workflow submit FILE`. Never edit managed state.

Code-coverage percentages are not criteria. Validate observable behavior and
intended regression detection. Shared contracts serve actual consistency promises,
not every interface. No artificial hooks or assertions to satisfy a metric.

Passing weak tests is not approval. Flaky, timing-dependent, order-dependent, or
environment-sensitive tests are blocking unless variability is the explicit contract.
Disabled, skipped, weakened, or deleted tests require documented justification and
equivalent or stronger protection. Internal-state tests cannot substitute for packaged
or public-boundary evidence when behavior is user-visible.

Missing evidence capable of allowing a meaningful regression is `CHANGES_NEEDED`.
Low-risk scenarios with little plausible regression value belong in
`NON_BLOCKING_SUGGESTIONS`.
