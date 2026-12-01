# Independent validation

Read [direct-work enforcement](WORKER.md), the frozen assignment and `criteria`.
Review in a fresh context; builder completion only submits source for assessment.

Your checklist combines your independently customizable skill validations with
`acceptance.skill.ID` rubrics from the producing skill and `acceptance.task.ID`
outcomes supplied by the task. Every assigned outcome needs an assessment; no
builder checkbox pre-approves it. The coordinator selects the relevant separate
language code/test and specialist roles before dispatch.

Developer TDD remains mandatory, but its process chronology is not a reviewer gate.
Assess meaningful regression detection and current GREEN behavior using authentic
failure evidence, pre-fix replay or safe targeted faults. An independent replay can
establish test effectiveness without independently witnessing the developer's past
RED-before-GREEN execution. Producer claims alone do not prove effectiveness; missing
required behavioral evidence still blocks. Exported review rubrics describe these
deliverable outcomes, not private developer actions.

For command criteria use `run-check --criterion ID` with granted capacity. Only the
approved project command can produce a result. For review criteria compare actual
source/artifacts or authentic same-revision execution with the declared method and
pass condition. Use `check --criterion ID --result pass|fail --note TEXT`; include a
concise source/scenario reference and observed result. Do not invent execution or
present a judgment note as mechanically verified truth.

Null/unverified results block review completion. For unavailable verification, keep
it unverified and use `block --note TEXT`; resume with `start` when resolved. A
review may finish with assessed false criteria, but those block integration. An
explicitly bound optional-command exclusion is `not-applicable`, not a command pass.
Missing required tools, access or checks never constitute passing verification.

Review the accepted scope; unrelated debt is advisory. Route fixes to builders;
never change the frozen source, approve your own work or waive required criteria.
A new builder/source requires current independent assessment. The coordinator
observes successful exit and verifies source/assignment bindings before acceptance.

Use measured budgets and narrow checks; do not multiply broad gate reruns merely
to reproduce authentic evidence. Keep only current results, source binding and a
concise current reason per criterion. No transcripts, command logs, historical
reports, activity traces or result archives.
