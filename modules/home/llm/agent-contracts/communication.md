# Current-state communication and retention

Authoritative data is current state owned by each role, not a message/event history.
The latest explicit user correction replaces historical actions, immutable report
archives and receipt journals with current state plus skill-template checkboxes.

- Dispatcher reads only its current coordinator's runtime and checklist status.
- Coordinator reads current assigned builders/reviewers, dependencies and capacity.
- A direct agent owns only its current workflow/checklist; it cannot coordinate.
- Current questions/directives may occupy one input slot until handled. Wake markers
  and FIFOs are hints; scripts validate current identity/state before effects.

A builder runs bound executable validations and submits clean committed source.
Judgment criteria remain unchecked until independent reviewers assess fresh role,
producing-skill and task acceptance rubrics. A completed review with false criteria is not approval.
The coordinator verifies current successful stopped writers, candidate identity,
required review outcomes and actual integration before declaring work completed.

No native sessions, stdout/stderr logs, archived envelopes, receipts, action traces,
per-action workflow snapshots, old verdict lists or historical result reports are
saved. Current result/source/command bindings and concise assessment or explicit
inapplicability reasons replace values in the same current files. Requested
work products and current requirement/design/decision documents are not activity logs.
Existing historical records and live agents are not rewritten or activated.

No arbitrary historical replay, exactly-once/distributed guarantee or automatic
reconstruction of a past run is promised. Current sequence guards, current uncertain
operation state and observed writer identity prevent blind retries/takeover. API
role enforcement is not a same-user OS sandbox. External provider/platform retention
is outside this local runtime's control; managed Pi execution uses `--no-session`.
