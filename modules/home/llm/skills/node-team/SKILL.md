---
name: node-team
description: Use when executing approved Node Stories or Sub-tasks through delegated workers.
---

# Node Delivery Entry Point

This is a launcher for the canonical [Director](../director/SKILL.md),
not another child supervisor. Read [ownership commands](../../agent-contracts/USAGE.md).

Use the [workflow engine](../../agent-contracts/ENGINE.md). From a Runtime/user
context, prepare the approved Story's `runtime-dispatch` run and start it with
`workflow runtime start RUN --model PROVIDER/MODEL`. Runtime places one Director;
the Director selects pinned per-Sub-task builders/reviewers and supervises them locally.
Inside a Director execution, continue that Story rather than launching another Director.

The Director uses `node-developer`, separate `node-code-reviewer` and
`node-test-reviewer`, plus all other materially affected language pairs and
triggered specialists. It owns dependency order, bounded resources, fixes, acceptance,
combined integration and authorized cleanup. Skill agents do only their assignment.

No raw JSON, schema versions, tracker initialization, automatic relaunch/takeover,
deployment or live-agent replacement. Approval of implementation is not approval
to activate a configuration.
