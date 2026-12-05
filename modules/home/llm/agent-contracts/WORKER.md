# Direct skill work

Follow [ENGINE.md](ENGINE.md) for managed execution and the
[Epic → Story → Sub-task hierarchy](HIERARCHY.md). `workflow` is the sole
supported orchestration path. Skills describe how to perform assigned work;
they do not create actors or confer Story ownership.

## Stable task descriptions

Descriptions are stable requirements, not execution state.
Only an explicitly approved requirements change permits editing a description.
Starting, reviewing, failing, repairing, resuming or completing work does not.
This applies to Story and Sub-task descriptions and acceptance-criterion definitions.

Use work-item status and current run/step results for progress; use structured
findings/repair feedback and acceptance assessments for failures and verification.
Do not append or prepend progress, findings, retries, handoffs or completion notes
to descriptions, or rewrite them to recover an execution. Shared procedures belong
in skills; shared design belongs in referenced approved documents, not repeated
parent/skill text in every task. Keep descriptions task-local and refer to relevant
requirement IDs/sections without dropping essential task-specific requirements.

This rule does not authorize shrinking existing live scope. An approved requirements
change follows normal scope/replanning gates; an oversized description is not
permission to silently compact it or bypass frozen-source/approval checks.

## Engine assignment

When `WORKFLOW_EXECUTION_ID` is set:

1. Read `workflow assignment`, the assigned skill and its pinned step's inputs,
   criteria and output contracts. Work only in the supplied scope and checkout.
2. Perform the assigned procedure. Developers follow TDD and focused local checks.
   The engine executes declared command steps, records source bindings and computes
   aggregate gates. Never fabricate a command pass or edit managed records.
3. Submit a bounded YAML or JSON Result using `workflow submit FILE`. Include
   `state: completed|blocked`, `outcome: pass|fail|unverified`, assigned typed
   `outputs`, a concise `reason` when needed, and source/scenario `evidence`.
   Match the actual assignment; a generic sample cannot replace required outputs.
4. Builders submit clean committed candidates, not acceptance. Independent reviewers
   assess the frozen source in fresh contexts. Failed reviews supply findings;
   unavailable required evidence remains unverified and blocks delivery.

Directors may additionally use `workflow item show KEY` for their own Story and
Sub-tasks. Other workers cannot read sibling or unrelated work through that API.
Only Runtime places Directors; the engine supervises the declared local workers.
Do not launch agents, self-approve, mutate issue status, merge/push, deploy, activate
host configuration or choose remote placement.

An actor's submission or exit is not delivery. Source changes require current
checks and independent reviews; integration and combined Story acceptance remain
separate gates. Retain requested work products, concise findings and evidence,
not transcripts, command logs or activity reports. Preserve engine records and
historical template versions; do not purge or overwrite them to retry work.

## Direct conversational work

Without an engine assignment, follow the user's authorized scope and report directly
to the user. Do not invent execution IDs, capabilities, workflow results or ownership.
Using a skill conversationally does not start an orchestrated delivery. If delivery
is requested, help the operator prepare an approved Runtime run as described in
[the operator guide](USAGE.md); do not create a parallel coordination system.
