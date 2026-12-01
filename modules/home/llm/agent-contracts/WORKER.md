# Direct skill work: enforced validation

## Workflow-engine execution

When `WORKFLOW_EXECUTION_ID` is set, follow [ENGINE.md](ENGINE.md). This section
supersedes legacy `agent-work` examples in individual skills. Read `workflow assignment`;
perform only the assigned step and submit its result with `workflow submit FILE`.
Directors may read their own Story/Sub-tasks with `workflow item show KEY`; workers
cannot use that interface to read sibling or unrelated work.
The engine runs declared command steps, records source bindings and computes gates.
Do not self-approve implementation, launch agents, edit managed state, merge/push,
deploy or choose remote placement. Builders commit their candidate; independent
reviewers assess the supplied revision and return source/scenario evidence and findings.
Story acceptance supplies an assessment for every criterion ID. Missing evidence is
unverified, not passing. Keep requested artifacts outside managed state and retain no
transcripts/activity logs. Specific templates govern your procedure; they do not
create extra actors.

## Legacy compatibility only

The following commands apply only when `WORKFLOW_EXECUTION_ID` is absent. They do
not define the new engine's work-item, run or execution schemas.

A Sub-task defines what to do. A skill explains how to do it well. A criterion defines
how the delivered result is validated. Instructions and self-attestations are not
completion evidence. Use the [Epic → Story → Sub-task hierarchy](HIERARCHY.md);
`task` in command names and JSON keys remains a compatibility term.

Read `agent-work assignment` and `agent-work criteria`, then `start`. Work only in
your assigned scope. Criteria declare their enforcement under `validation`:

- **command**: request capacity, then `run-check --criterion ID`. The runner uses
  the exact template-defined Task command from the assigned repository root, with
  isolated stdin and discarded
  output. Exit status determines the result; `check --result pass` cannot override
  it. A different `--command`, directory override or native substitute is rejected.
  Sub-task creation binds the standard commands automatically. Missing root Taskfiles,
  targets or tools fail; there is no fallback. Commit before acquiring validation.
- **review**: builders leave these unchecked. Independent reviewers receive fresh
  copies as `acceptance.skill.ID`, plus Sub-task outcomes as `acceptance.task.ID`.
  Compare the frozen result with the declared method and pass condition. Only a
  reviewer can use `check --criterion ID --result pass|fail|unverified --note TEXT`.
  A passing or failing assessment needs a concise source/scenario reference and
  observed result. A note is an accountable judgment, not mechanically proven truth.
- **state**: coordinator criteria are computed from current Sub-task/delivery state,
  not supplied booleans. Use `agent-coordinate check --criterion ID`.

For commands marked optional by the template, the coordinator may bind an explicit
inapplicability reason at Sub-task creation. Running that criterion records
`not-applicable`, not a passing command. Optional does not mean silently skippable;
applicable commands use their template's standard Task target. Missing access/tools
are not reasons to waive a required gate.

Code-coverage percentages are not criteria or completion gates. Validate observable
behavior, intended failure detection and relevant failure/recovery paths instead.

`finish` on a builder means **source submitted for independent validation**: all
local command criteria must pass (or have explicitly bound inapplicability), the
candidate must be clean and committed, and judgment criteria remain unchecked.
It is not Sub-task acceptance. Sub-task creation requires independent review whenever
judgment criteria exist. The coordinator observes successful writer exit before
accepting the submission and dispatching reviewers.

A reviewer finishes only when every assigned criterion is evaluated, including
inherited skill and Sub-task acceptance rubrics. A false result permits completion of
the assessment but blocks integration. An unverified/null required result blocks
review completion. Use `block --note TEXT` for unavailable verification; resume
with `start` when resolved. Never copy a builder's results or fix reviewed source.

Current validation is bound to the assignment, template, command and committed
source. Source changes invalidate current results; completed source cannot be
silently replaced. Release capacity after checks. Interrupted commands fail closed:
no automatic rerun, lock removal, owner takeover or duplicate launch.

Retain only current state and each criterion's latest result, source binding and
concise assessment/inapplicability reason. Updates replace values. No command logs,
transcripts, past reports, receipts or activity histories. Requested code, PRDs and
design documents are project work products, not agent reports. Parent input is one
current instruction via `receive`. After `finish`, give a short acknowledgement.
