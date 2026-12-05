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

`workflow` is the sole supported orchestration path. Retired shell-runtime records
are not engine stores and are not migrated, reinterpreted or deleted automatically.
Historical template versions and engine payload meanings remain intact. No live
agent replacement, automatic takeover, Jira synchronization, transcript journal or
host activation is implied by source changes.
