# Workflow contracts

`workflow` is the sole supported orchestration path. Read the
[engine guide](ENGINE.md), [operator guide](USAGE.md),
[hierarchy](HIERARCHY.md), [design](../../../../docs/workflow-engine.md) and
[decision register](../../../../docs/workflow-decisions.md).

The records are separate:

- [Work items](work-item.template.yaml): Jira-compatible intent, hierarchy,
  links, acceptance criteria and issue status.
- Workflow definitions: generic workflows are typed Go structs in
  `packages/workflow/src/builtin*.go`; agent procedures live alongside their skills.
  `workflow template bootstrap` installs immutable versioned definitions.
- [Runs](workflow-run.template.yaml): pinned bindings, concrete inputs,
  logical parentRunID, results, recovery and completion gates.
- [Executions](execution.template.yaml): actor/node/supervision and process metadata.
  Command executions are not extra agent actors.

Runtime supervises Directors; one current Director delivers one Story through local
builders, independent reviewers, integration and acceptance. A shared durable store
enforces claims and resource admission. Jira synchronization is out of scope.

Skill discovery/rubric metadata is descriptive, not a second execution protocol.
The engine executes `steps`, typed outputs and completion gates. Historical versioned
YAML may retain ignored compatibility headers; those do not restore retired commands
or change pinned workflow meaning. Existing records are not migrated or purged.

See [workers](WORKER.md), [reviews](REVIEWING.md), [retention](communication.md),
[supervised Rex](REX.md), [Story drafts](STORY-FILES.md) and
[the Jira comparison](jira-field-comparison.md). Source changes do not activate host
configuration or replace running agents.
