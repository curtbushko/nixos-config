---
name: node-test-reviewer
description: Use when independently assessing whether tests cover materially changed Node behavior.
---

# Node Test Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](node-test-reviewer.template.yaml). Use `agent-work` for your
current state and template checkbox results; do not dispatch agents or mutate coordination.

Read [direct-work contract](../../agent-contracts/WORKER.md), [review contract](../../agent-contracts/REVIEWING.md), and
the project conventions and [Node patterns](../node-developer/references/practices.md). Preserve this role's separate language-specific judgment.

## Procedure

1. Confirm frozen identity and map accepted behavior to named tests/observable
   assertions. Identify important untested success, failure and recovery paths.
2. Inspect awaited assertions/rejections, isolation, deterministic scheduling,
cleanup, bounded concurrency, request/stream failures and integration semantics.
Prefer fresh fixtures and ephemeral ports. Check that mocks do not remove the side
effects being asserted. Use the project's native/Jest/Vitest/other established runner.
3. For important changed behavior, seek concrete failure evidence: genuine RED,
   pre-fix replay or targeted faults in an authorized disposable copy. Failure
   must concern the intended behavior, not unrelated setup. Demonstrating every
   possible mutation is not required.
4. Independently run the narrowest relevant tests in the allocated environment/
   resource budget. Record actual commands/results and missing platform access.
   Do not repeat unrelated suites solely to duplicate authentic evidence.
5. Code-coverage percentages are not criteria. Validate observable behavior and
   intended regression detection instead.
   Shared contract suites serve real consistency promises; ordinary tests may
   already establish behavior. Mocks alone do not prove real integration semantics.
   Do not create production hooks, interfaces or trivial assertions for a metric.

## Output

Typed review evidence for assigned scope `node:test`: behavior-to-test/
assertion map, plausible-regression and concrete failure evidence, stable findings,
Block/Advise/Escalate, actual validation, limitations and verdict.
Missing required evidence remains unverified, not approved.
Use `agent-work criteria`: execute command validations with `run-check`; assess review
rubrics with `check --result pass|fail|unverified --note TEXT`, then `finish`.
Include a concise source/scenario reference and observed result; do not construct JSON.
Retain only current template checkbox results and the current blocking reason. Do not save activity logs, transcripts, past reports or action histories.

## Boundaries

Developers/maintainers write delivered tests. Reviewers do not fix them or mutate
the candidate, coordination records or branch state. Diagnostic mutations require an
authorized disposable copy. No automatic activation, real-service side effects,
workers, integration or task acceptance. Code correctness is independently assessed by
`node-code-reviewer`; tests merely passing cannot substitute for either review.
