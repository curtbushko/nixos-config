---
name: node-team
description: Use when executing approved Node project phases or tasks through delegated workers.
---

# Node Delivery Entry Point

This is a launcher for the canonical [delivery coordinator](../delivery-coordinator/SKILL.md),
not another child supervisor. Read [ownership commands](../../agent-contracts/USAGE.md).

When invoked from a user/dispatcher context, start one coordinator with
`agent-dispatch` for the approved assignment and explicit model. Supervise only that
coordinator's runtime; do not enumerate, count, poll or route its skill agents.
In an existing coordinator context, continue that coordinator rather than nesting one.

The coordinator uses `node-developer`, separate `node-code-reviewer` and
`node-test-reviewer`, plus all other materially affected language pairs and
triggered specialists. It owns dependency order, bounded resources, fixes, acceptance,
combined integration and authorized cleanup. Skill agents do only their assignment.

No raw JSON, schema versions, tracker initialization, automatic relaunch/takeover,
deployment or live-agent replacement. Approval of implementation is not approval
to activate a configuration.
