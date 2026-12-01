---
name: go-team
description: Use when executing approved Go Stories or Sub-tasks through delegated workers.
---

# Go Delivery Entry Point

This is a launcher for the canonical [Director](../director/SKILL.md),
not another child supervisor. Read [ownership commands](../../agent-contracts/USAGE.md) and the
[Epic → Story → Sub-task hierarchy](../../agent-contracts/HIERARCHY.md).

Use the [workflow engine](../../agent-contracts/ENGINE.md). From a Runtime/user
context, prepare the approved Story's `runtime-dispatch` run and start it with
`workflow runtime start RUN --model PROVIDER/MODEL`. Runtime places one Director;
the Director selects pinned per-Sub-task builders/reviewers and supervises them locally.
Inside a Director execution, continue that Story rather than launching another Director.

The Director uses `go-developer`, separate `go-code-reviewer` and
`go-test-reviewer`, plus all other materially affected language pairs and
triggered specialists. It owns dependency order, bounded resources, fixes, acceptance,
combined integration and authorized cleanup. Skill agents do only their assignment.

No raw JSON, schema versions, tracker initialization, automatic relaunch/takeover,
deployment or live-agent replacement. Approval of implementation is not approval
to activate a configuration.
