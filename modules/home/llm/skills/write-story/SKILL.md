---
name: write-story
description: Use when capturing an agreed conversation as one verifiable Story proposal within an approved Epic.
---

# Capture One Agreed Story

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](write-story.template.yaml) and the [hierarchy](../../agent-contracts/HIERARCHY.md).
Capture one coherent Story under the human-owned Epic, not a whole Epic or
implementation dump; use `to-stories` for multi-Story planning.

1. Read the agreed conversation and referenced approved requirements/design. Preserve
   accepted decisions, stable requirement IDs, approval sources and explicit non-goals.
2. Extract context, deliverable, concrete numbered acceptance criteria, known files/
   interfaces, TDD/observable verification, dependencies, constraints and open questions.
3. Identify producer/consumer prerequisites and parallelization boundaries. Do not
   infer dependencies from numbering or duplicate progress as body checkboxes.
4. Preserve occupied artifact paths and existing evidence. New requirements remain
   proposals; obtain approval only for consequential unresolved scope, not settled work.
5. Save the requested Story proposal in the assigned output location,
   run bound executable validations with `agent-work run-check`, then finish. The coordinator owns grouping, ordering and Sub-task dependency mutations.

Do not initialize collections, create raw record JSON, invent schema versions,
launch agents or accept Sub-tasks. Specific criteria are useful; vague "add tests" items
are not. Each eventual Sub-task includes its own test/implementation/refactoring loop.
