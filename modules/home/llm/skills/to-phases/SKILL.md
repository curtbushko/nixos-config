---
name: to-phases
description: Use when proposing a phased dependency graph and requirement coverage from approved requirements/design.
---

# Requirements to Delivery Phases

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](workflow.template.json). Produce a plan proposal, not coordination state.

1. Read the supplied approved requirements/design, stable requirement IDs, constraints,
   public contracts and actual approval sources. Identify consequential gaps.
2. Propose coherent, independently verifiable milestones covering every accepted
   requirement. Identify deliverable, producer/consumer prerequisites, interface
   inputs/outputs, integration points, ownership overlap and verification.
3. Prefer actual task edges; reserve whole-milestone barriers for genuine needs.
   Numbering/order never creates a dependency or forces independent work into a chain.
4. Map every requirement to phases, eventual tasks and observable evidence. Keep
   deferred scope/rationale and unresolved choices explicit; do not invent approval.
5. Describe self-contained, ownership-bounded implementation tasks including their own
   RED/GREEN/refactor cycle. Do not separate tests into independently completable work.
6. Save the requested readable phased-plan proposal in the assigned project output
   location, run bound executable validations with `agent-work run-check`, then finish. The coordinator assesses it and applies approved task edges with its scripts.

No tracker initialization, raw JSON, mirrored progress, agent launches, source implementation,
scope approval or task acceptance. Preserve existing artifacts and stable identities.
