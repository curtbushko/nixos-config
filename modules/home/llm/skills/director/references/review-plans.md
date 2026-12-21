# Review selection and acceptance

The Director records pinned `builder`, `reviewer` and Story `acceptance` bindings
before dispatch. Mixed-language Stories use per-Sub-task `childBindings`.
Every builder needs independent reviewers. Go/Node/Zig builder templates declare
required code/test review scopes; infrastructure selects maintenance and every
materially affected language pair. Embedded Bash/Nix/Go/etc. counts; incidental
references alone do not add a language.

| Specialist | Trigger |
|---|---|
| `go-architecture-reviewer` (`go:architecture`) | Consequential Go resource/interface/composition, persistence or cross-component changes; enforce Family Tree Architecture |
| `node-architecture-reviewer` (`node:architecture`) | Consequential Node package/async boundaries, persistence, startup or shutdown changes |
| `zig-architecture-reviewer` (`zig:architecture`) | Consequential Zig module/build wiring, allocator/lifetime, ABI or persistence changes |
| security | Trust, permissions, untrusted input, sensitive operations/data |
| usability | Human/automation task completion, errors/recovery, accessibility |
| maintenance | Dependencies, repository configuration, CI, packaging/build/release |

Select each triggered language architecture role as an independent pinned reviewer
binding; mixed-language boundaries need each materially affected language's judgment.
These scopes supplement code/test reviews, not replace them or collapse into a generic
`architecture` verdict. Shared review transport does not confer another language's
architectural authority. For other languages, report an uncovered consequential
architecture scope rather than silently using an unrelated reviewer.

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
