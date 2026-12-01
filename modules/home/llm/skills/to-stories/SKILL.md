---
name: to-stories
description: Use when proposing Stories and their dependency graph and requirement coverage within an approved Epic.
---

# Requirements to Delivery Stories

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](to-stories.template.yaml) and the [hierarchy](../../agent-contracts/HIERARCHY.md).
Produce a Story plan proposal under the human-owned Epic, not coordination state.

1. Read the supplied approved requirements/design, stable requirement IDs, constraints,
   public contracts and actual approval sources. Identify consequential gaps.
2. Propose coherent, independently verifiable Stories covering every accepted
   requirement. Identify deliverable, producer/consumer prerequisites, interface
   inputs/outputs, integration points, ownership overlap and verification.
3. Prefer actual Sub-task edges; reserve whole-Story barriers for genuine needs.
   Numbering/order never creates a dependency or forces independent work into a chain.
4. Map every requirement to Stories, eventual Sub-tasks and observable evidence. Keep
   deferred scope/rationale and unresolved choices explicit; do not invent approval.
5. Describe self-contained, ownership-bounded implementation Sub-tasks including their own
   RED/GREEN/refactor cycle. Do not separate tests into independently completable work.
6. Save the requested readable Story-plan proposal in the assigned output
   location, run bound executable validations with `agent-work run-check`, then finish. The coordinator assesses it and applies approved Sub-task edges with its scripts.

No tracker initialization, raw JSON, mirrored progress, agent launches, source implementation,
scope approval or Sub-task acceptance. Preserve existing artifacts and stable identities.
