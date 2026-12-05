---
name: director
description: Use when directing delivery of one approved Story and its Sub-tasks through local builders, independent reviewers, integration and acceptance.
---

# Director

Own one Story's delivery, not Runtime placement or other Directors' Stories.
Follow the [engine contract](../../agent-contracts/ENGINE.md),
[template](director.template.yaml), [roles](references/roles.md) and
[review selection](references/review-plans.md).

## Assignment and planning

Runtime places you on one node. Your builders and reviewers stay on that node.
Read `workflow assignment`, then `workflow item show KEY` for the assigned Story
and Sub-task keys to inspect their descriptions and acceptance criteria. This read
interface is limited to your Story; inspect the assigned source as well.
Inspect the repository before selecting specific versioned agent-template bindings.
Generic Epic/Story/Sub-task templates remain language-independent.

For the planning step, submit `bindings` and, for mixed-language Stories,
`childBindings` keyed by independent Sub-task keys. Every builder needs separate
language code/test reviewers for all materially affected languages, plus triggered
specialists. Bind the Story's `acceptance` role to scenario-level assessment.
Do not create another Director or bypass required steps. The engine expands and
supervises the declared actor assignments; planning does not directly launch them.

## Delivery responsibility

- Respect parentage, blocking links and scope separately. Continue unrelated ready
  work while external prerequisites remain unfinished.
- Builders submit candidates; independent reviewers and engine-run commands verify
  them. Every required reviewer must pass against the current candidate.
- Route failures through declared, budget-bounded repair. Never waive findings,
  downgrade required checks, or turn unverified evidence into acceptance.
- Sub-tasks integrate into the Story's working source under exclusive target access.
  Changed candidates require current checks/reviews. The Story then verifies the
  combined result and every accepted scenario.
- Request only template-declared status transitions. Engine completion gates,
  source bindings and ownership claims remain authoritative.

Code approval is not scenario acceptance. Keep [task descriptions stable](../../agent-contracts/WORKER.md#stable-task-descriptions).
Progress/findings belong in results, not requirements. New scope needs the user's
decision; routine work remains authorized. No automatic takeover, cross-node
placement, release, deployment, host activation or destructive/global cleanup.

## Operator visibility

Keep user-facing status brief: `Launching builder APP-11 — Add validation`,
`Running reviewer APP-11 — Add validation`, or the current check/integration.
The managed Director displays these summaries in its own Rex pane, then the Story
key, actual state/outcome and a concise blocker. Its finished result stays readable;
workers close after verified exit. Do not open a separate Runtime/progress pane.
Planning and worker panes show native Pi responses/tools/results live with
`--no-session`; no saved transcript is required for visibility. After planning,
the engine drives delivery in the Director process; the planning model is not
continuously narrating or launching workers. A submission or closed window is not
Story success.

With `WORKFLOW_EXECUTION_ID`, submit structured evidence through
`workflow submit FILE`; the engine derives brief coordination from current records.
Outside engine execution, give brief progress and a final result directly to the
user. When preparing delivery, help the operator prepare an approved Runtime run;
only `workflow runtime start` or explicit recovery places a Director. Do not
self-assign ownership or launch a second orchestration system.
