# Agent ownership cleanup: proposed plan and task breakdown

> Historical planning snapshot: shell-runtime commands below are retired under
> `WORKFLOW-20261203-204414`; use the [workflow engine](../modules/home/llm/agent-contracts/ENGINE.md).
> The open transport/implementation statements below
> predate **SKILLS-20261127-141030 — Accepted** (owner files and durable messages).
> They are retained as history, not current approval blockers. See the
> [implementation report](agent-ownership-implementation.md) and current
> [ownership command guide](../modules/home/llm/agent-contracts/USAGE.md).

Status: implementation authorized by the user's explicit request. This document
is an implementation plan, not a live task collection. The companion TSV is a static dependency/coverage fixture,
not another task-status database. No tracking store was initialized. The previous
task tool was removed; this plan does not reintroduce it or assume its storage layout.

Prepared: 2026-11-27 (UTC).
Decision: **SKILLS-20261127-123453 — Accepted**. The explicit persistence/transport
selection gate remains open; implementation evidence is recorded separately.

## 1. User-established constraints

The following constraints come from the user's explicit corrections, not inferred
approval of earlier assistant proposals:

- **Dispatcher -> Coordinator -> Skill agents** is the dispatch hierarchy.
- The dispatcher dispatches/supervises the coordinator, not its child agents.
- Only the coordinator knows/tracks its subordinate agents and their work.
- Skill agents do direct assigned work and report to their coordinator.
- Runtime, workflow and coordination are separate categories.
- One runtime template, one coordination template and skill-specific workflow
  templates with common fields are required.
- **No schema versions** are needed now. Do not add schemaVersion/templateVersion
  fields or version negotiation to the new public contracts.
- Communication must be consistent and defined. **Communication transport remains
  undecided**; no file-mailbox, event bus, RPC or conversation transport is approved.
- Scripts should own field construction, allowed state values and transitions;
  agents should not assemble JSON or use jq for ordinary work.
- **No dependency on the retired task tool** or its storage conventions. Storage
  and communication choices are separate decisions, not inherited dependencies.

The user's subsequent implementation request authorizes the plan's state contracts,
script surfaces and within-scope engineering choices. It does not select the explicitly
undecided persistence/transport, or authorize live migration/activation.

## 2. Outcomes and requirements

| ID | Required outcome |
| --- | --- |
| R01 | Dispatch follows dispatcher -> coordinator -> skill agents, with no relay through the dispatcher for child work. |
| R02 | Dispatcher runtime data contains only its coordinator identity/location/observations; no child registry, count, or enumeration. |
| R03 | Coordinator owns child assignments, dependency/ordering decisions, reservations, result handling and task completion. |
| R04 | Skill agents perform direct work and can report only their assigned workflow fields; they cannot mutate plans, launch agents or complete durable tasks. |
| R05 | Provide one shared runtime template, one shared coordination template and declared per-skill workflow templates with common fields. |
| R06 | New public templates/commands do not require schema versions or user-authored JSON; internal adapters preserve historical formats as necessary. |
| R07 | State values and transitions are finite, centrally enforced and checked together with evidence/preconditions; no unrestricted status patch command. |
| R08 | Define messages, acknowledgements, duplicates, ordering and recovery before choosing/implementing the communication transport. |
| R09 | Runtime, workflow and coordination have separate compact queries; runtime supervision does not invoke domain-specific workflow reducers. |
| R10 | Each owned record has one writer; state changes are serialized, identity-bound, idempotent and reject stale inputs without partial writes. |
| R11 | Each implementation task includes regression tests and measurable acceptance; source checks do not masquerade as live-agent behavioral verification. |
| R12 | Do not depend on the removed task tool or its storage layout. Preserve existing worktree changes, identities, artifacts and deployment safety; no implicit initialization or migration. |
| R13 | Inventory all 54 current skills and make each skill's workflow ownership/template resolution explicit, including aliases and reference-only skills. |
| R14 | Preserve independent language/specialist reviews, current-candidate evidence, integration verification and existing user approval boundaries. |

Non-goals: a new task database, a generic arbitrary-field editing CLI, a replacement
agent framework, automatic coordinator takeover, automatic activation, and changing
which independent reviews are required.

## 3. Responsibility and storage boundaries

| Owner | Writes/owns | Reads/receives | Explicit exclusions |
| --- | --- | --- | --- |
| Dispatcher | Its coordinator runtime handle and observations | Coordinator launch context; coordinator-level availability/progress signals | Child skill IDs/counts, review findings, dependency graph, child dispatch |
| Coordinator | Coordination records; its local child execution tracking; accepted workflow results | Approved plan, child workflow reports/results, its direct child process observations | Reporting child topology to dispatcher; interpreting a process exit as accepted work |
| Skill agent | Progress, blockers and typed result for its assigned workflow through the reporting script | Prefilled assignment, own field rules, scoped artifact inputs | Direct coordination-store writes, dependency edits, other runs, process supervision, integration |

A common runtime format does not imply a global runtime registry. Reuse private
launcher/process-observation helpers where appropriate, but the dispatcher has no
API that discovers the coordinator's child runs. Its public runtime record targets
the coordinator only. Child execution handles stay in coordinator-owned context.

Storage is an explicit implementation choice in T02/T03, not an existing dependency.
The coordinator alone owns authoritative coordination state and accepted workflow
results; the dispatcher owns its separate coordinator runtime observations.
Communication artifacts cannot become a second coordination store or establish
workflow acceptance. Keep one authority per owned record and access it through
scripts, not hand-edited JSON. Role markers are not an OS sandbox. No particular
database, directory layout or replacement tracker is selected.

If the coordinator dies, the dispatcher reports that fact and preserves its handle.
It does not automatically restart the coordinator or kill/relaunch children it does
not own. Recovery requires confirmed stoppage and authorized ownership transfer;
the resumed coordinator reconciles its own child context before dispatching more work.

## 4. Proposed script surfaces

Names and flags below are proposed contracts, not installed commands. Implement as
thin Bash entry points over shared private helpers. Reuse still-applicable execution
provider capabilities where verified; do not require the removed task tool or revive
its wrappers as dependencies.
Use jq internally if helpful; agents should not see or author JSON mutation payloads.
New packaged commands belong in `modules/home/scripts/` and must be registered in
`modules/home/scripts/default.nix` with their runtime dependencies.

| Script | Caller | Responsibility |
| --- | --- | --- |
| `agent-dispatch` | Dispatcher | Launch, inspect and supervise only its coordinator; return bounded runtime observations. |
| `agent-coordinate` | Coordinator | Plan/task relationships, readiness, child dispatch, result collection, transitions and completion. |
| `agent-work` | Skill agent | Read own assignment; start/report/block/resume/finish own workflow; construct typed skill results. |

Illustrative operations:

```bash
agent-dispatch --repo "$REPO" coordinator start --assignment-file "$ASSIGNMENT"
agent-dispatch --repo "$REPO" coordinator status --run "$COORDINATOR_RUN"

agent-coordinate --repo "$REPO" ready --plan "$PLAN"
agent-coordinate --repo "$REPO" dispatch --task "$TASK" --skill go-developer
agent-coordinate --repo "$REPO" task state --task "$TASK" --to in-progress
agent-coordinate --repo "$REPO" task block --task "$TASK" --reason-file "$REASON"
agent-coordinate --repo "$REPO" collect --wait 30s
agent-coordinate --repo "$REPO" task complete --task "$TASK"

agent-work assignment
agent-work start
agent-work progress --stage testing --summary-file "$SUMMARY"
agent-work block --reason-file "$REASON"
agent-work result revision --commit "$COMMIT" --tree "$TREE"
agent-work result check --command 'task test' --result pass --evidence-file "$EVIDENCE"
agent-work finish
```

`agent-work` takes its assignment/run identity from a validated supplied context, not
an arbitrary task/run selector. Result-building subcommands are enabled only by the
assigned skill's field contract. Reviewers get finding/verdict operations; planners
get proposal/coverage operations. Text/evidence can come from files without embedding
large prose or secrets in shell arguments. No universal `set-field` escape hatch.

Commands default to short useful output, separate stdout from diagnostics, and may
provide structured read output for automation. New writes all go through validated
operations. Unknown flags, fields, statuses, enum values and wrong-owner requests
fail with actionable errors and no state mutation.

## 5. Proposed state model and transition rules

The vocabulary below is the approved implementation starting point. Its pure
validation layer is implemented under `modules/home/llm/agent-contracts/`; mutation
and execution behavior still require the T03 persistence/transport choice.
Keep common status small. Skill-specific stages such as RED, testing, reviewing or
integration remain `stage`/typed outcome fields, not new common status values.

### Coordinator-owned task states

Allowed values: `pending`, `in-progress`, `blocked`, `completed`, `failed`, `cancelled`.
`ready` is derived from approvals, dependencies and resources, not independently set.
These are script-owned state values. The selected persistence implementation must
preserve the same validated state/transition semantics without exposing unrestricted
backend patching. No native task-tool status mapping or live-data rewrite is required.

| From | To | Required guard |
| --- | --- | --- |
| pending | in-progress | Approved scope, satisfied dependencies, valid assignment and reserved ownership/capacity. |
| pending or in-progress | blocked | Nonempty blocker and reason; retain outstanding execution/resource ownership. |
| blocked | in-progress | Explicit blocker resolution and current readiness; never duplicate an existing writer. |
| in-progress | completed | Accepted skill results, required current reviews and integration/verification policy, plus confirmed no remaining writers. |
| in-progress or blocked | failed | Explicit terminal failure reason, retained recovery artifacts and confirmed stopped writers. |
| pending, in-progress or blocked | cancelled | Recorded authority/reason and confirmed stoppage before finalizing cancellation. |
| completed, failed or cancelled | pending | Dedicated authorized reopen operation; reassess ancestors/dependents and use fresh run identities. |

All commands, including `task state --to completed`, invoke the same guarded reducer
as `task complete`; there is no bypass that simply writes a string. Same action ID
plus identical input is a no-op retry; changed content under that identity is rejected.
Stale expected run/prior-action identity is rejected. Approval of a plan alone does
not establish atomic compare-and-swap or a locking service: T05 must implement and
verify serialization against the chosen persistence mechanism. Do not infer a lease,
allow stale-lock takeover or replace a live owner from a quiet terminal.

### Skill-owned workflow state

Use the same proposed six common values, with scoped transition rules. A workflow
may complete after successfully producing a negative review; its typed verdict is
`CHANGES_NEEDED`, and the coordinator's task remains incomplete. `agent-work finish`
means the assigned result is valid and delivered according to the communication
contract, not that the enclosing task/plan is accepted or integrated.

A skill may resume a blocked assignment only with recorded resolution and unchanged
valid authority. A coordinator cancellation request does not prove the process has
stopped; workflow reporting and direct-child process evidence remain distinct.

### Dispatcher-owned runtime observations

Proposed process values: `starting`, `running`, `exited`, `unknown`.
Proposed health values: `active`, `stalled`, `unreachable`, `unknown`.
An exited process also has an actual exit code where known. Observations include
source and freshness. A heartbeat proves availability, not work progress; stalled
needs a defined progress threshold and evidence. Runtime does not have task acceptance
or child-count fields. These are observations, not arbitrary agent-set statuses.

## 6. Templates and field rules

Templates are generated/prefilled by tools. Field definitions specify name, type,
required conditions, allowed values, writer and invariants. Use one authoritative
field-rule source rather than hand-maintained copies of the same allowlists.

| Template | Common contents | Filled by |
| --- | --- | --- |
| Runtime | Coordinator record/run references, provider handle, process/health observations, observation/progress time, exit evidence, own artifact pointers | Dispatcher/tools; optional bounded coordinator-level report |
| Coordination | Stable plan/task references, parent, dependencies and conditions, order, approved scope, state, owner, reservations, child references, result acceptance pointers | Coordinator/tools |
| Per-skill workflow | Skill, record/run/assignment identity, common state, stage, typed inputs/progress/result, evidence pointers, limitations | Coordinator/tools prefill assignment; skill fills only declared progress/results |

Every skill directory must have an explicit template declaration. Proposed handling:
independently dispatchable skills resolve their own full template; reference-only
skills declare that they supplement a role; aliases point to the canonical template
without copying it. This classification is not permission to collapse independently
customizable code/test/specialist roles. T02 records user approval of this treatment
before changing how a skill can be dispatched.

Put common template/field definitions in a tool-neutral shared contract directory
under `modules/home/llm/` and per-skill workflow definitions beside each skill.
Do not introduce version fields. Historical artifacts, if actually needed, are read
without requiring their removed producer or changing their original bytes.

## 7. Communication decision gate

Define the logical interactions before selecting how they travel:

- Dispatcher -> coordinator: approved assignment and its execution context.
- Coordinator -> dispatcher: coordinator-level receipt/availability/progress/result
  notification only; no child topology or child work payloads.
- Coordinator -> skill: bounded assignment, clarification, revision or cancellation.
- Skill -> coordinator: receipt, progress, blocker, clarification or typed result.

Every interaction needs identity, sender/recipient scope, correlation, immutable
message/action ID, required fields, acknowledgement rules, duplicate handling,
causal ordering, timeout meaning, durable result pointers, retention and restart
reconciliation. Transport acknowledgement, accepted result and stopped process are
three different facts. Do not promise exactly-once delivery; aim for idempotent effects
under retryable/at-least-once delivery and tested replay handling.

T03 compares local artifact/message queues, supported host event delivery, and a
combination of durable artifacts plus wakeups, including owned-state persistence.
It must inspect available interfaces,
not invent Rex/Pi capabilities. The user selects a transport before T04 implements
it. Contract validation/templates/state tests can proceed before that choice.
No live agent startup, ownership takeover or task migration is implied by a prototype.

## 8. Implementation tasks

All tasks below are proposed, not dispatched or marked complete. The TSV lists
prerequisites explicitly; row/phase order is not an implicit dependency. Each code
change owns RED/GREEN/refactor tests in the same task, not a later test-only task.
Repository infrastructure is implemented by a maintainer with relevant Bash/Nix
knowledge; skills/contracts use the skill-authoring guidance. Existing separate
language/specialist review routing remains required for materially changed behavior.

### T01 Inventory and freeze the baseline

P1, shared. Inventory all 54 skills, current state fields/reducers, launcher calls,
output contracts and installed/source differences. Treat removed-tool references as
legacy assumptions to remove, not active dependencies. Record field ownership and
representative query/launch/handoff measurements using supported tools only. Preserve the existing dirty
worktree as input; do not revert earlier improvements. Capture old/no-guidance skill
baselines before editing if live-model evaluation is authorized. Proof: V01.

### T02 Define ownership, fields, templates and finite transitions

P1, shared; after T01. Finalize exact allowed states and writer permissions, common
field definitions, transition guards, per-skill classification and template paths.
Write table-driven fixtures for every permitted/forbidden edge and missing field.
Obtain approval of material contract choices; no schema versions. Proof: V02.

### T03 Specify communication and compare supported transports

P1, shared; after T02. Specify the interactions in section 7, mock the common contract,
inspect actual host APIs and compare durability, wakeups, complexity and recovery.
Produce one recommendation with limitations and obtain the user's transport and
owned-state persistence choices.
No production transport selection by inference. Proof: V03.

### T04 Implement the selected communication adapter

P2, shared; after T03 and explicit transport approval. Implement send/receive/ack/replay
operations behind the approved contract, including partial writes, interrupted sends,
identity checks, cancellation requests and retention. Use disposable fixture contexts;
no new authoritative task database. Proof: V04.

### T05 Implement shared state and write guards

P2, shared; after T02,T03 and approval of owned-state persistence. Build private common Bash helpers for argument/field validation,
finite states, transition preconditions, idempotency, stale-action protection,
serialization and safe writes against the selected storage contract. Verify its
actual atomicity guarantees and handle partial failures idempotently; do not assume
transactions or depend on removed tooling.
Reject arbitrary JSON/status patching. T04 and T05 may run in parallel only after
reserving disjoint files/interfaces. Proof: V05.

### T06 Implement dispatcher runtime script and template

P3, dispatcher; after T04,T05. Add `agent-dispatch`, the shared runtime template and
coordinator-only process observations. Runtime status does not load workflow details.
Enforce that dispatcher commands/data cannot enumerate or dispatch skill agents.
Preserve stopped/unreachable coordinator evidence without automatic takeover. Proof: V06.

### T07 Implement coordinator script and coordination template

P3, coordinator; after T04,T05. Add `agent-coordinate` for plan/task relationships,
DAG checks, readiness/order, child reservations, guarded states, resource admission,
accepted result publication and completion. Child tracking is local to this owner.
Only coordinator-facing commands can launch/inspect skill agents. Proof: V07.

### T08 Implement per-skill template registry and generator

P3, shared; after T02,T05. Resolve one workflow declaration for every skill, compose
common fields with skill-owned typed fields and generate bounded assignments/result
skeletons. Preserve independent role customization and exact source identities.
Check types, allowed values, missing/unknown fields and writer ownership. Proof: V08.

### T09 Implement direct-work reporting script

P3, skill; after T04,T05,T08. Add `agent-work` with start/progress/block/resume/result/finish
operations using a supplied validated assignment context. Provide typed result builders
for developer, planner and each reviewer family; no raw jq or arbitrary task targeting.
Acknowledge only validated delivery, never durable task acceptance. Proof: V09.

### T10 Integrate hierarchical dispatch and bounded handoffs

P4, coordinator; after T06,T07,T09. Implement a tool-neutral execution-provider
integration so the dispatcher launches only the coordinator and the coordinator
launches children directly. Audit historical launcher code for reusable behavior,
not required commands or dependencies. Prefill fields, pass only
role/scope-relevant artifact inputs, and preserve the single-coordinator recursion and
startup-publication guards. Resource admission is explicit request/grant/release at
the coordinator boundary, not static CPU values interpreted as permission. Proof: V10.

### T11 Separate category queries and completion collection

P4, coordinator; after T10. Implement category projections behind owner-specific
read interfaces over the selected owned state. Batch coordinator child status, report missing/running/received
workflow results, and consume/disposition handled results before waiting again.
Dispatcher runtime reads do not replay domain-specific delivery reducers; detailed
workflow evidence is fetched only on demand. Measure the selected storage mechanism's
actual read costs rather than adding a shadow cache/database. Proof: V11.

### T12 Update every skill and its ownership instructions

P4, skill; after T08,T10,T11. Update dispatchable skills, team entries, coordinator,
shared worker contracts and aliases to use the approved scripts/templates. State
exactly which fields are generated, worker-owned, required at finish or conditional,
and how blockers/questions/results are reported. Reference-only skills declare their
owner. Remove contradictory JSON instructions and global-runtime assumptions. Proof: V12.

### T13 Preserve historical compatibility and recovery

P4, shared; after T10,T11. Inventory which historical artifacts actually need to be
read or preserved; do not mandate compatibility with a removed tool. Add narrow
read-only adapters only for approved, still-relevant inputs, without installing or
invoking their producer. Preserve identities, blockers and original bytes. Refuse
unsupported inputs explicitly; do not revive retired schemas as the new state model.
Child recovery remains coordinator-owned. Proof: V13.

### T14 Exercise integrated faults and behavioral scenarios

P5, shared; after T06,T07,T09,T10,T11,T13. Add realistic disposable end-to-end drills
across fake/safe processes: coordinator loss, child interruption, duplicate results,
stale assignments, partial publication, wrong owners, contradictory outcomes, occupied
resources and graph changes. Deterministic process tests do not prove model adherence.
If explicit model/tool access is authorized, compare baseline/candidate skills in fresh
contexts with repeated samples and record actual actions, artifacts and limitations.
Without it, label live-model behavior unverified rather than claim success. Proof: V14.

### T15 Package commands and wire verification tasks

P5, shared; after T06,T07,T09,T12,T13. Register all three scripts and dependencies in
`modules/home/scripts/default.nix`; extend Taskfile checks without removing current
regressions. Ensure source and packaged entry points resolve the same helpers and
contracts on Darwin/Linux. No activation. Proof: V15.

### T16 Independent review and final integrated verification

P5, shared; after T12,T14,T15. Freeze the integrated candidate. Obtain independent
Bash code/test and materially affected Nix code/test reviews, plus triggered
architecture/security/usability/maintenance assessments. Fix blockers under existing
authority; repeat current-candidate checks as required. Compare query/launch bytes,
calls and completion delay with T01. Report deterministic, live-host and live-model
results separately. No self-review described as independent review. Proof: V16.

### T17 Authorized rollout and rollback rehearsal

P6, shared; after T16 and separate deployment approval. Validate activation in an
appropriate host/session, start fresh agents, rehearse restart/rollback and document
unsupported active records. No `task switch`, live migration, dispatcher takeover or
existing coordinator replacement without applicable explicit authority. Preserve
old results/identities and do not auto-downgrade new records on rollback. Proof: V17.

## 9. Verification scenarios

These are future implementation acceptance scenarios, not claims that the planned
scripts exist. The current plan itself has a separate static verification test.

### V01 Baseline and ownership map

All current entry points/54 skill declarations are accounted for; accepted corrections
map to R01-R14. Capture call/byte counts and skill context sizes with repeatable fixtures.

### V02 Complete transition matrix

Enumerate all source/target pairs for both proposed common state machines. Check legal
values, required reasons/resolutions/evidence, forbidden edges, terminal/reopen rules,
unknown/typo values and no-write failures. A negative review completes its workflow
without completing the task. User approves the final contract before enforcement.

### V03 Communication contract review

For every logical interaction, verify sender/recipient, fields, acknowledgements,
duplicates, ordering, delivery failure, cancellation and restart behavior. Record real
capability evidence and the user's transport selection; absent approval blocks T04.

### V04 Adapter conformance and retry tests

Deliver duplicate/out-of-order/interrupted messages. Identical retries have one effect;
changed payloads under one ID fail. Missing acknowledgements never imply either work
acceptance or safe relaunch. Test actual selected adapter semantics, not only mock recall.

### V05 Atomicity and state guard failures

Use fake storage and disposable real instances of the chosen persistence mechanism.
No removed task-tool installation is part of the test environment. Inject failures before,
during and after writes; preserve valid prior state and recover partial publication
idempotently. Exercise competing/stale commands and no-writes-on-validation-failure.
Test script input as untrusted data: traversal, symlinks, quoting and wrong contexts.

### V06 Dispatcher isolation

With one coordinator and ten simulated children, the dispatcher observes only its
coordinator. A missing/unreachable coordinator does not cause child enumeration,
restart, termination or task acceptance. Runtime queries work even when workflow
payload validation is deliberately made unavailable.

### V07 Coordinator DAG, ordering and acceptance

Reject cycles, unknown prerequisites and ownership/resource collisions. Ready tasks
from independent phases are eligible even when earlier numbered work is blocked.
Incomplete/missing review/integration evidence prevents completed state. A stored
completed label alone cannot satisfy delivery dependencies. Reopen reassesses dependents.

### V08 Template coverage and field ownership

Resolve all 54 skill declarations with no copied alias divergence. Generated runtime
and coordination templates plus skill workflows have no new version fields. Required,
conditional and enum checks are executable. Generated identities cannot be overwritten
by a skill. Independent language reviewer templates remain independently customizable.

### V09 Direct work only

A skill can report its stage/blocker/result through command flags/files without jq.
It cannot change dependencies, inspect sibling contexts, launch agents, replace IDs
or complete a durable task. Invalid/missing typed result fields identify the precise
field and leave the previous valid report intact. Wrong-owner contexts are rejected.

### V10 Hierarchy, handoff and resources

The dispatcher launches one coordinator; that coordinator launches all skill agents.
No relay or recursive coordinator handoff. Fingerprints/source identities match the
assigned candidate. Builders receive relevant unresolved findings; reviewers receive
only assigned scope/necessary dependencies. A heavy check starts only after a grant;
blocked/retried/released grants cannot exceed admitted capacity.

### V11 Query isolation and collection consumption

Runtime reads invoke no skill-specific reducer and expose no child counts. Coordinator
summaries omit full requirements/findings and avoid per-child redundant diagnosis.
Already-handled results do not repeatedly wake collection; new results are detected
without log/session polling. Replay never causes duplicate publication or completion.
Report actual storage/provider calls and bytes, not hypothetical constant-time reads.

### V12 Skill instruction application

Static checks cover every skill's script/template resolution, field ownership and
absence of conflicting instructions. Use bounded practical assignments for developer,
planner and reviewer. Separate template validity, instruction recall and observed
live agent compliance. No paid/live model calls without authorized model/access.

### V13 Historical reads and safe recovery

Read old completed summaries unchanged and preserve active blockers/spec/source links.
Fail incompatible writes explicitly. Compare before/after originals in fixtures. A
resumed coordinator reconciles its own children before dispatch; a dispatcher does
not perform child recovery. No production migration is exercised by these tests.

### V14 Integrated fault drill

Prove that running process != progressing work, exited process != accepted output,
and delivered message != accepted result. Drop messages/stop processes at each boundary;
no duplicate writer, silent success or lost blocker. Preserve evidence and list the
smallest recovery action. Model runs, if authorized, retain prompts/model/skill hashes
and repeated-sample observations separately from deterministic fixtures.

### V15 Packaging and command-surface checks

ShellCheck/shfmt all new/changed Bash, `task fmt` when Nix changes, smallest Nix
parse/evaluation/build for the three packaged tools, then relevant broader validation.
Run tool-neutral ownership, state, communication and execution-provider checks plus
applicable skill contract tests. Retire or adapt relevant historical tests instead
of requiring removed-tool commands. Verify source and packaged entry points in fixtures.
Unavailable platform/build checks are not passing checks; no switch/activation here.

### V16 Frozen independent review and efficiency evidence

Current-candidate reviews cover ownership enforcement, state semantics, trust boundaries,
CLI help/errors, approved artifact compatibility and tests that detect plausible regressions.
Record actual integrated verification and T01 comparisons, with separate unverified
live-host/model items. No blocker downgrades, invented approval or claims of global locks.

### V17 Rollout/rollback demonstration

Only after explicit authorization, confirm which helper/skill paths fresh sessions load.
An existing coordinator remains unduplicated; rollback stops new dispatch safely,
preserves records and uses compatibility readers or fails closed. No reset/overwrite
of newer user state or automatic record downgrades. Record retained resources/limitations.

## 10. Execution order and open gates

Critical dependency chain: T01 -> T02 -> T03 -> T04 -> T06/T07/T09 -> T10 -> T11 ->
T12/T13 -> T14/T15 -> T16 -> T17. Contract/template design and fixtures in T02 can
proceed before storage/transport selection; production adapter/state work in T04/T05
waits for the T03 choices. TSV prerequisites are authoritative
for this draft graph; the chain is explanatory, not additional dependencies.

Open user choices:

1. The implementation request establishes authority for the proposed state vocabulary,
   guards and ownership classification; routine details need no repeated approval.
2. Select the communication transport on T03 evidence. This remains open now.
3. Approve owned-state persistence before T04/T05 use it; do not choose a replacement
   tracker/database or initialize storage merely because this draft exists.
4. Authorize live-model evaluation/deployment separately where applicable.

## 11. Current plan verification and implementation status

Run `task agent-verify-ownership-plan` (or directly
`bash modules/home/llm/tests/agent-ownership-plan_test.sh`) to verify the proposed
17-task graph, uniqueness, known prerequisites, cycle freedom, R01-R14 coverage,
linked verification scenarios, local links and key accepted constraints. The test
also verifies that duplicate tasks, cycles, unknown prerequisites and missing
requirement coverage fail for their intended reasons, not setup errors. These checks
validate the plan's structure, not the proposed state machine or future agent behavior.

Earlier verification at 2026-11-27T17:41:31Z: the ownership-plan task passed its Bash syntax/style
checks and positive/negative graph fixtures. Existing skill role-structure checks
and `git diff --check` also passed. This was not an independent architecture review
or an implementation/live-agent execution evaluation.

Rechecked 2026-11-27T18:18:00Z after the removed-tool correction: the plan task,
positive/negative graph fixtures, retired-tool dependency guard, Bash syntax checks
and `git diff --check` passed. T05 now explicitly depends on the T03 persistence
choice; no replacement storage or communication transport was selected implicitly.

Implementation has begun: shared template skeletons, the 54-skill inventory and
read-only finite-state/transition validators are implemented and tested. See
[implementation evidence](agent-ownership-implementation.md) for exact coverage and
limitations. The public ownership commands, per-skill assignment/result templates,
state mutations, launchers and transport are not yet implemented. T03 requires the
explicit persistence/transport choice before T04/T05 and dependent work. No existing
source modifications were reverted, state store initialized, agents dispatched or
activation/migration performed.

## 12. Source references

Existing source can contain retired-tool assumptions; it is evidence to audit, not
a requirement to retain those dependencies. The user corrections in section 1 govern.

- [Ownership/role decision history](../modules/home/llm/skills/director/references/decisions.md)
- [Behavioral evaluation requirements](../modules/home/llm/skills/skill-creation/references/evaluation.md)
- [Static proposed task graph](agent-ownership-tasks.tsv)
