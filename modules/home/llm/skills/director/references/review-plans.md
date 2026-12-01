# Review selection and acceptance

The Director records pinned `builder`, `reviewer` and Story `acceptance` bindings
before dispatch. Mixed-language Stories use per-Sub-task `childBindings`.
Every builder needs independent reviewers. Go/Node/Zig builder templates declare
required code/test review scopes; infrastructure selects maintenance and every
materially affected language pair. Embedded Bash/Nix/Go/etc. counts; incidental
references alone do not add a language.

| Specialist | Trigger |
|---|---|
| architecture | Consequential interfaces, persistence, cross-component/operational design |
| security | Trust, permissions, untrusted input, sensitive operations/data |
| usability | Human/automation task completion, errors/recovery, accessibility |
| maintenance | Dependencies, repository configuration, CI, packaging/build/release |

Inspect actual behavior and the candidate diff, not filenames alone. If the selected
bindings cannot cover the actual scope, do not accept it using unrelated reviewers.
Report the binding/scope gap for an explicit current plan; no silent waiver.

A builder's passing workflow means submission after local checks. Independent
reviewers assess current source and assigned producer/work-item criteria. A review
execution may finish with outcome fail; every required verdict must pass before
delivery. Unverified evidence cannot satisfy a gate. The engine aggregates the
required set, not majority votes or copied builder checkboxes.

Route repairs to builders, not reviewers. Changed candidates invalidate affected
checks/reviews and consume the declared recovery budget. Sub-tasks integrate under
exclusive target access; divergent source must be prepared and reviewed again.
Final Story checks assess the combined revision and every accepted scenario.

Retain concise current findings and input/evidence bindings. No transcript, command
log, per-action report or event journal is needed to establish independent results.
Use focused checks while preserving all mandatory template gates. Broad checks
belong at their declared boundaries, not at every unrelated update.

No routine reapproval of authorized work. New material scope, security-risk
acceptance, deployment and host activation remain the user's decisions.
