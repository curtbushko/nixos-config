---
name: write-phase
description: Use when capturing an agreed conversation as one implementation-phase proposal.
---

# Capture One Agreed Phase

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](workflow.template.json). Capture one coherent phase, not a whole
project or implementation dump; use `to-phases` for multi-phase planning.

1. Read the agreed conversation and referenced approved requirements/design. Preserve
   accepted decisions, stable requirement IDs, approval sources and explicit non-goals.
2. Extract context, deliverable, concrete numbered acceptance criteria, known files/
   interfaces, TDD/observable verification, dependencies, constraints and open questions.
3. Identify producer/consumer prerequisites and parallelization boundaries. Do not
   infer dependencies from numbering or duplicate progress as body checkboxes.
4. Preserve occupied artifact paths and existing evidence. New requirements remain
   proposals; obtain approval only for consequential unresolved scope, not settled work.
5. Save the requested phase proposal in the assigned project output location,
   run bound executable validations with `agent-work run-check`, then finish. The coordinator owns grouping, ordering and task dependency mutations.

Do not initialize collections, create raw record JSON, invent schema versions,
launch agents or accept tasks. Specific criteria are useful; vague "add tests" items
are not. Each eventual task includes its own test/implementation/refactoring loop.
