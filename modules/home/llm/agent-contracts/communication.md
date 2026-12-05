# Workflow communication and retention

The shared engine store is authoritative. Work items, immutable template snapshots,
runs, executions, source bindings, findings and assessments remain distinct.
Runtime supervises Directors; each current Director owns one Story and its local
workers. Logical child runs and Rex tabs do not create additional ownership.

Managed actors read `workflow assignment` and report assigned outputs and concise
source/scenario evidence with `workflow submit FILE`. The engine validates actor
capability, input/source bindings, process exit and aggregate gates. A disconnected
or unknown writer retains exclusion; communication failure never permits takeover.
Explicit operator recovery creates a fresh execution without deleting prior records.

Retain requested project work products and durable workflow evidence. Do not save
native sessions, stdout/stderr logs, transcripts, receipts or activity journals.
Managed Pi uses `--no-session`; external provider retention is outside this runtime's
control. Live visibility is independent of persistence: native Pi responses, tools,
results and errors remain visible during execution. Finished workers close only
after known quiescence. The Director displays brief coordination/final results and
keeps its stopped terminal readable; no transcript/log file is created. It is not
an active owner merely because the result pane remains. Preserve unknown actors
and unrelated user panes.

Source edits do not activate configuration, restart agents, migrate records or
publish project state. Existing historical records remain untouched. Same-user
filesystem authority is not an OS sandbox. See [ENGINE.md](ENGINE.md) and
[REX.md](REX.md) for supervision, recovery and session reuse.
