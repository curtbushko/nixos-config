# Workflow engine and compatibility contracts

New Story delivery uses the `workflow` application and the [Director](../skills/director/SKILL.md).
Read the [engine guide](ENGINE.md), [hierarchy](HIERARCHY.md),
[design](../../../../docs/workflow-engine.md) and
[decision register](../../../../docs/workflow-decisions.md).

The records are separate:

- [Work items](work-item.template.yaml): Jira-compatible intent, hierarchy,
  blocking/informational links, acceptance criteria and issue status.
- Workflow definitions: generic Epic/Story/Sub-task workflows are typed Go structs
  in `packages/workflow/src/builtin*.go`; specific agent YAML templates remain
  alongside their skills. `workflow template bootstrap` installs both.
- [Runs](workflow-run.template.yaml): pinned versions/bindings, concrete inputs,
  logical parentRunID, current results, recovery and completion gates.
- [Executions](execution.template.yaml): executionID, actor/node/supervision and
  process metadata. Command executions are not extra agent actors.

Runtime places/supervises Directors; a Director delivers one Story with local
builders/reviewers. A shared durable store enforces claims and resource admission.
Jira synchronization is out of scope. No source change activates installed host
configuration or replaces a running agent.

## Legacy compatibility

`current.sh`, `validation.sh`, `execute.sh` and
[the old command guide](USAGE.md) support existing isolated `agent-*` assignments.
Their runtime-specific state/recordRef fields remain unchanged. New workflow actors
must use the engine's assignment/submission protocol, not those compatibility APIs.
[workflow-common.template.yaml](workflow-common.template.yaml) is the legacy
skill-checklist envelope, not a Jira issue or a new engine run.

Existing rubric metadata remains in skill YAML for compatibility. The new engine
executes the versioned `steps` definition. Mutable engine records are JSON; authored
templates are distinctly named YAML. Historical records are not migrated or purged.

See [worker reporting](WORKER.md), [reviews](REVIEWING.md),
[retention](communication.md) and the [Jira comparison](jira-field-comparison.md).
