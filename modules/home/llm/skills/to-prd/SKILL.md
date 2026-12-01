---
name: to-prd
description: Use when synthesizing conversation context into a PRD proposal with explicit requirements, evidence and open decisions.
---

# Conversation to PRD

Follow [direct-work ownership](../../agent-contracts/WORKER.md), your
[workflow template](to-prd.template.yaml), `prd`, and the
[Epic → Story → Sub-task hierarchy](../../agent-contracts/HIERARCHY.md).

Use the supplied conversation and actual repository context. Do not restart a full
interview for information already given. Distinguish accepted requirements, proposals,
assumptions and unresolved decisions; preserve corrections and immutable requirement IDs.

1. Identify users, problem, outcomes, current behavior and concrete constraints.
2. Map accepted requirements to observable acceptance scenarios, priorities and explicit
   non-goals. Record unknowns/risks without inventing stakeholders, research or approval.
3. Draft a coherent PRD artifact in the assigned output/scratch scope. Existing artifacts
   require inspection; do not overwrite them or initialize a work-item collection.
4. Validate coverage, contradictions, feasibility dependencies and approval sources.
   Ask only consequential unresolved questions; routine drafting details are yours.
5. Save the requested PRD in the assigned project output location, run bound executable
   validations with `agent-work run-check`, then finish the workflow. A written PRD/proposal is not approval to implement or change coordination.

The coordinator owns Sub-task relationships and publication. No new agents, raw record
JSON, schema versions, implicit migration or Sub-task acceptance.
