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
`workflow runtime start RUN --model PROVIDER/MODEL --rex`. Runtime places one Director;
the Director selects pinned per-Sub-task builders/reviewers and supervises them locally.
Inside a Director execution, continue that Story rather than launching another Director.
Follow [stable task descriptions](../../agent-contracts/WORKER.md#stable-task-descriptions):
launch, review, repair and resume use current results/findings, not expanded descriptions.

## Rex session layout

Read the [Rex skill](../rex/SKILL.md) and its installed CLI guide before placement.
Reuse the existing Story-named Rex session for the Story working directory. Create a
new Rex session named after the Story only when none exists (use its stable key).
A new session starts with the Director; reuse opens a fresh Director execution tab,
not another session or a resumed old process. Use a separate Rex tab for each sub-agent,
including builders and reviewers; label tabs with their role and execution ID.
Run Runtime in the caller's existing context, not a new Runtime/progress tab.
The Director pane shows live Pi planning, then brief coordination and the final
Story result; it remains readable after exit. Workers show live Pi tools/results
without saved sessions and close after verified exit.
All tabs use the same shared Story checkout, not per-agent directories. Tabs do
not permit overlapping writes or changes to frozen review source.

Runtime still places/supervises the Director; the Director owns its workers.
Use `--rex` on the assigned Director node with a same-user local Unix Rex server;
the engine creates the session/tabs and observes actual actor exit. Preserve
`--rex` on explicit resume. If the installed launcher lacks this flag, rebuild it
rather than starting unsupervised duplicates, creating cosmetic tabs or falling
back to headless actors. See [supported launch/recovery](../../agent-contracts/REX.md).

The Director uses `go-developer`, separate `go-code-reviewer` and
`go-test-reviewer`, plus all other materially affected language pairs and
triggered specialists. It owns dependency order, bounded resources, fixes, acceptance,
combined integration and authorized cleanup. Skill agents do only their assignment.

Never hand-edit managed records, invent execution authority, initialize a parallel
tracker, automatically relaunch/take over, deploy or replace live agents. Approval of implementation is not approval
to activate a configuration.
