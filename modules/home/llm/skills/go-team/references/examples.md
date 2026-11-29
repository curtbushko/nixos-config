# Go delivery example

Read the [current command guide](../../../agent-contracts/USAGE.md) and
[independent review contract](../../../agent-contracts/REVIEWING.md).
An approved PRD supplies requirements; an optional RFC supplies interfaces.
The coordinator owns task prerequisites, ordering, ownership and resource limits.
Independent ready tasks may overlap; numbering alone creates no barrier.

A Go builder receives its approved scope and source workspace, performs the work
and regression-first checks, then updates only its current template checkboxes.
It calls `finish` when its criteria are met. It does not approve the task.

The coordinator observes successful builder exit and accepts its current completion.
Separate Go code and test reviewers start with fresh unchecked templates and assess
that exact source independently. A completed review with a false criterion blocks
delivery; the coordinator routes fixes back to a builder and requires current reviews.

After all required review criteria pass, the coordinator integrates the approved
source, runs assigned acceptance checks and completes the task. Retain only current
state and template checkbox results, not logs, transcripts, past reports or histories.
Unknown/interrupted owners are not automatically replaced or relaunched. Live
migration, activation and deployment still need explicit authorization.
