# Historical shell ownership implementation

> Historical evidence, not current operating instructions. The shell runtime and
> its public commands are retired under `WORKFLOW-20261203-204414`.
> Use the [workflow engine](../modules/home/llm/agent-contracts/ENGINE.md).
> Dated results below describe the earlier implementation, not the current package.

## Accepted contract

`SKILLS-20261128-101050` records the user's explicit correction: retain only current
state and checkbox results for criteria declared in the skill template. Builders
submit source after local executable checks; independent reviewers validate judgments
and task outcomes. `SKILLS-20261129-100508` refines criteria into enforcement contracts.
This supersedes history-backed action/message/receipt/report retention in the
historical implementation plan and earlier source audit. Those documents do not
establish current logging requirements.

The hierarchy remains dispatcher → coordinator → direct skill agents. The dispatcher
observes only its current coordinator. The coordinator owns task relationships,
resource admission, review routing and acceptance. Direct agents own only their
current workflow/checklist. No schema versions or retired tracker dependency.

## Current source

- Three public commands: `agent-dispatch`, `agent-coordinate`, `agent-work`.
- Shared state implementation: `modules/home/llm/agent-contracts/current.sh`;
  executable/source-bound validation: `modules/home/llm/agent-contracts/validation.sh`.
- Every dispatchable skill declares its own customizable `criteria` in its workflow
  template. References/aliases resolve explicitly; all 53 active declarations are covered.
- Criteria declare command enforcement, independent review methods/pass conditions
  or computed coordinator-state checks. Every command criterion names its exact
  standard repository-root Task command, shared across languages/reviewers and
  automatically bound to task inputs. Directory overrides, native substitutions
  and manual passes cannot satisfy them. Code-coverage metrics are not criteria.
- Current results are boolean/null or explicit optional-command `not-applicable`,
  replaced in place with source/command bindings or concise assessment reasons.
  Changed source invalidates results. Unknown criteria and changed assigned
  template/task validation inputs are rejected.
- Producing-skill review rubrics and individual task acceptance outcomes become
  fresh required reviewer criteria; builders cannot mark these as passing.
- Each task/role has one current slot. A fresh reviewer starts unchecked. Builder
  completion cannot pre-approve a review; a completed review with false criteria
  blocks integration. Current source identity and successful writer exit are checked.
- No action arrays, replay journal, archived envelopes/receipts, per-update snapshots,
  old verdict lists or agent activity reports remain in the active implementation.
- Managed Pi sessions use `--no-session`; process stdout/stderr are discarded. A
  bounded-memory Bash tool replaces Pi's default large-output .log spooling.
  Other automatically discovered extensions/MCP tools are disabled for managed runs.
- Current questions/answers use a single current input slot and wake marker, not a
  conversation archive. Current uncertain operation/lock state fails closed.

## Verification status

The enforcement update adds regression cases for manual-pass/substitution rejection,
missing bindings, source invalidation, explicit inapplicability, independent rubric
and task acceptance, and derived coordinator results. Its live-model behavior and
independent source review have not been established by these synthetic checks.

The earlier current-only replacement's deterministic suite exercises builder completion, separate fresh reviewer
checks, failed-review rejection, actual integration, bounded file counts across
repeated updates/reviewer replacement, exact declared criterion IDs and absence of
activity logs, transcripts and history fields. Native-session stubs, memory-only
large-output tests, targeted lifecycle tests, lint/format and native Nix package
build/smokes passed for that earlier candidate. That current-state replacement completed independent required
reviews and actual isolated integration at `d2104dfacec72cfac4620d62139c43e8a2fb1f1f`.
The coordinator's current requirements/builder/review/integration checkboxes are true,
its state is completed and its process positively exited 0. Reviewed repairs were
applied here and the final checkout ownership/package checks passed. Earlier
history-backed approvals were not relabelled as approval of this replacement.

## Boundaries

Current process identity, assignment/source binding, current sequence/operation,
requirements, resource reservations and checkbox outcomes are operational state, not
an activity history. Requested code/design/PRD work products remain in the project.
There is no arbitrary historical replay or reconstruction guarantee. No automatic
stale-owner takeover, duplicate launch, OS sandbox, distributed exactly-once or
hard memory-enforcement claim is made.

Existing historical records and unrelated dirty work remain untouched. No original
checkout commit, activation, live-agent replacement, production migration, secret
access, destructive cleanup or garbage collection is authorized or performed.
Passing synthetic/source checks does not prove untested live-model compliance,
whole-workflow efficiency, full-host compatibility or rollout behavior.

See the current [command guide](../modules/home/llm/agent-contracts/USAGE.md) and
[communication/retention contract](../modules/home/llm/agent-contracts/communication.md).
