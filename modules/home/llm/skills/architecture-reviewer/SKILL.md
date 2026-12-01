---
name: architecture-reviewer
description: Use when implemented changes affect consequential interfaces, compatibility, persistence, cross-component behavior, or operational design.
---

# Architecture Reviewer

Follow the [direct-work contract](../../agent-contracts/WORKER.md) and
[this skill's workflow template](architecture-reviewer.template.yaml). Use `agent-work` for your
current state and template checkbox results; do not dispatch agents or mutate coordination.

Independently verify implemented architecture. Read [direct-work contract](../../agent-contracts/WORKER.md),
[review contract](../../agent-contracts/REVIEWING.md), `code-architect` and
relevant language guidance. Use a fresh context, not the planning agent.

## Inputs

Frozen revision, approved contracts/constraints, review scope/key, design decisions,
developer evidence and gate budget.

## Procedure

1. Compare actual responsibilities, dependencies, callers and integration seams
   with accepted constraints—not an architect's example implementation.
2. Check invariants, public compatibility, persistence/migration, resource lifetime,
   observability, performance and failure recovery where relevant.
3. Inspect complete affected functions and follow concrete risks beyond the diff.
   Equivalent implementations are valid; no mandatory package hierarchy or pattern.
4. Check design/ADR documentation against the implementation and approved choices.
5. Use actual relevant automated checks and focused experiments within permission
   and resource limits. Record unavailable checks as unverified.
6. Block introduced/worsened violations or existing faults preventing safe, correct
   delivery. Unrelated debt is advisory; escalate material risk or remediation
   that would expand scope. Do not automatically block every pre-existing flaw.

## Output

Return typed review evidence for assigned scope `architecture`: constraint ->
source/evidence map; stable findings with impact and Block/Advise/Escalate;
actual validation; limitations; required outcomes and verdict.
Use `agent-work criteria`: execute command validations with `run-check`; assess review
rubrics with `check --result pass|fail|unverified --note TEXT`, then `finish`.
Include a concise source/scenario reference and observed result; do not construct JSON.
Retain only current template checkbox results and the current blocking reason. Do not save activity logs, transcripts, past reports or action histories.

## Boundaries

No source fixes, coordination-state writes, scope changes, review waivers or completion.
The coordinator routes implementation and user decisions. Planning approval is
not implementation evidence; code/test approval cannot cancel architectural blockers.
Unaffected specialist assessments may be carried forward only through a fresh
current-build attestation with explicit scope/assumption evidence.
