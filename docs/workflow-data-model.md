# Workflow data model

The independent engine separates Jira-shaped work items, versioned workflow definitions (typed built-ins and external YAML),
durable workflow runs and managed actor executions. See the
[accepted design](workflow-engine.md), [decision register](workflow-decisions.md) and
[operator/actor guide](../modules/home/llm/agent-contracts/ENGINE.md).

Runtime supervises Directors across nodes. One Director delivers one Story with
local builders/reviewers; child runs are composition records, not extra actors.
Work-item parentage, logical run parentage and process supervision are distinct.

Templates declare typed data flow, literal values versus explicit references,
prerequisites, required reviewers, resource access, bounded recovery, completion
and work-item status transitions. Results bind to the assessed source and scope.
Completed execution is not passing assessment or delivered work. Story acceptance
requires criterion-level evidence against the combined integrated source.

The [legacy common checklist](../modules/home/llm/agent-contracts/workflow-common.template.yaml)
and `agent-*` commands remain compatibility interfaces for isolated old assignments.
Their state/recordRef fields are runtime-specific, not Jira fields. No live record
migration, automatic takeover, Jira synchronization, transcript journal or host
activation is implied by source changes.
