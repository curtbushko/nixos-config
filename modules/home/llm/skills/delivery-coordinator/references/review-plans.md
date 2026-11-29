# Current review selection and acceptance

Select materially affected languages with `task add --language LANGUAGE`; each
requires separate code/test judgments. Select specialist scopes with
`--require-review architecture|security|usability|maintenance` and explain the
trigger in the task brief. Selection is based on actual behavior, not filenames
alone. Go/Node/Zig/Bash/Nix implementation and embedded code need their relevant
customizable reviewers; incidental references do not add a language automatically.

| Specialist | Trigger |
|---|---|
| architecture | Consequential interfaces, persistence, cross-component/operational design |
| security | Trust, permissions, untrusted input, sensitive operations/data |
| usability | Human/automation task completion, errors/recovery, accessibility |
| maintenance | Dependencies, repository configuration, CI, packaging/build/release |

A builder completes its own template checklist. The coordinator accepts its current
completion after successful actual writer exit, then assigns independent reviewers.
Each reviewer starts with a fresh unchecked checklist and assesses the exact current
candidate. Passing builder boxes are not reviewer evidence or automatic approval.
A completed review may have false boxes; those unmet criteria block acceptance.

Route fixes to the builder, never reviewers. A new candidate invalidates old review
acceptance. Reassess only the actual current scope; do not turn advisory unrelated
work into required criteria or invent approval. Real integration and assigned
acceptance checks follow current passing reviews and stopped writers.

Retain current state and current template checkbox results only. No action histories,
old verdict lists, report archives, transcripts, log files or receipt journals.
Record a concise current unmet criterion/reason, not a narrative of past activity.
Required judgments remain independent; no history archive is needed to prove that
both builder and reviewer performed their own current checks.

Use focused independent checks and measured command budgets. Broad candidate and
integration gates remain required when assigned, but do not repeat a broad suite
per reviewer or confuse a bounded collect wait with a command timeout. No routine
phase permission gate; material scope/security changes retain user authority.
