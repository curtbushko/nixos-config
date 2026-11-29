# Current workflow data model

The runtime keeps only current operational state and the latest checkbox results
for criteria declared in each skill template. There is no activity or event journal.

- The dispatcher observes only its current coordinator's identity, process and status.
- The coordinator owns current task relationships, assignments, resource admission,
  independent review and acceptance.
- Criteria declare enforcement, not instructions: exact standard root Task commands,
  independent review rubrics or derived coordinator-state validators.
- Builders submit clean committed source after local executable validation. Judgment
  criteria remain pending; reviewers independently assess fresh producing-skill,
  task acceptance and own-role criteria. Submission is not task acceptance.
- Current results bind to source, assignment, template and command or concise
  independent assessment. Source changes invalidate results. Optional command
  inapplicability is explicit and distinct from a command pass. Code-coverage
  metrics are not criteria; command definitions never select component directories.
- A completed review with unmet criteria blocks acceptance. Current source identity,
  successful writer exit and actual integration remain checked.

Progress and checklist updates replace current values; they do not append history.
No native sessions, command logs, archived reports, receipts or action histories are
created. Current requirement and decision documents and requested work products are
not agent activity logs. Existing records are not implicitly migrated or activated.

See the [current command guide](../modules/home/llm/agent-contracts/USAGE.md),
[skill checklists](../modules/home/llm/agent-contracts/workflow-common.template.json)
and [communication/retention contract](../modules/home/llm/agent-contracts/communication.md).
