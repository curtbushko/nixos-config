# Workflow engine

The `workflow` application implements the [accepted design](../../../../docs/workflow-engine.md).
It is independent of Jira; Jira synchronization is out of scope. Work items,
versioned templates, workflow runs and managed executions are separate records.

## Ownership

- Runtime places and supervises Directors, locally or through SSH.
- One Director owns one Story, selects specific per-Sub-task bindings and supervises
  its workers on the Director's node. Logical child runs are not extra actors.
- Builders submit candidates. Required independent reviewers and command checks
  assess the same source revision. Every required reviewer must pass.
- Sub-tasks integrate into the Story working source. The Story verifies the combined
  source and each acceptance criterion before its guarded Done transition.
- Epic scope/acceptance remains human-owned. Directors cannot execute Epic delivery.

The engine enforces Story claims, declared exclusive resources, required outputs,
input bindings and completion/status gates. A process exiting is not acceptance.
Run state is pending/in-progress/blocked/completed/failed/cancelled. Outcomes are
pass/fail/unverified/null. Work-item statuses are independently template-defined
and categorized To Do/In Progress/Done.

## Setup and operator interface

The CLI defaults to `.workflow/` at the Git repository root, even when invoked from
a subdirectory. It does not default to a home-directory/global store. `--store` takes
precedence over `WORKFLOW_STORE`; either can select an explicit absolute, canonical,
owner-controlled store. Outside a Git checkout, an override is required. Existing
stores are not moved or imported automatically.

Multiple nodes must see **the same filesystem store**, with atomic rename and
exclusive directory creation.
Separate stores are separate engines, not replicated peers. The store uses one atomic
current-state database and an exclusive mutation lock; there is no transcript/event log.

The five generic workflows are compiled into the tool as typed Go definitions.
Standalone bootstrap needs no template directory or YAML parser for those built-ins.
Installed packages additionally provide `WORKFLOW_SKILL_ROOT` for agent procedures;
without it, bootstrap installs only the built-ins. `WORKFLOW_TEMPLATE_ROOT` is no
longer used. Custom YAML definitions can still be installed with `template install`.

```bash
workflow template bootstrap
workflow item put .workflow/work-items.yaml
workflow run create .workflow/story-run.yaml
workflow runtime start story-run --model PROVIDER/MODEL --rex
workflow run show story-run
```

Keep planning definitions and run requests under the repository-root `.workflow/`
alongside the engine state. The file arguments above are relative to your current
working directory; repository-root store discovery does not rewrite input paths.
For remote nodes, explicitly share that store path rather than creating independent
node-local stores.

Planning skills author separate draft Story files under `.workflow/stories/`, not
one combined Markdown plan. See [the Story-file contract](STORY-FILES.md). Draft
creation is not engine publication or scope acceptance; version 2 planner results
report `storyFiles` paths. An authorized operator imports approved records separately.
Parents and linked records must be available; cross-referencing drafts can be
assembled into an array for atomic import using the existing interface.

`item put` accepts one work item or an array, validates independent keys, hierarchy,
acceptance IDs and typed issue links atomically. It cannot directly change an existing
item's status. Human owners use `epic status KEY --from STATUS --to STATUS` for
Epics only; this cannot bypass Story/Sub-task acceptance. Keys are preserved; the engine does not generate dotted Sub-task keys
or impose Jira's numbering on existing identifiers.

A Runtime request contains only its own workflow inputs and Director binding:

```yaml
runID: story-run
template: {id: runtime-dispatch, version: 1}
inputs:
  story: APP-10
  targetNode: node02
  subtasks: [APP-11, APP-12]
  sourceRevision:
    repository: /absolute/story-worktree
    commit: FULL_GIT_COMMIT_ID
  integrationTarget:
    repository: /absolute/story-worktree
    branch: story/app-10
  repairBudget: {maxCycles: 3}
bindings:
  director:
    - template: {id: director, version: 1}
```

For Go/Node/Zig team delivery, use `--rex` from the assigned Director node with
a same-user local Unix Rex server. Runtime reuses the Story-key session, creating
one only if none exists. A new session starts with the Director; explicit recovery
uses a fresh Director execution tab in the existing session. Each worker has its
own role/execution-ID tab. Ambiguous legacy matches require `--rex-session FULL_ID`,
not another duplicate session.
Actual tty-backed actors remain direct children of their engine supervisors;
capabilities, cancellation, exit/quiescence and source gates remain enforced.
Known-stopped worker terminals close automatically; the stopped Director result
remains readable. Workflow records retain authoritative evidence, not terminal
history. Unknown writers remain blocked.
Unsupported remote Rex placement fails closed, without a headless fallback.
See [supervised Rex launch](REX.md) for exact invocation, recovery and rebuilding.

Prepare one clean Story working branch/checkout before launch, and use that same
repository path for `sourceRevision` and `integrationTarget`. The Director, builders,
reviewers and command checks all work in that checkout. The local adapter does not
create per-execution worktrees; replacement executions reuse the prepared checkout.
Review independence means fresh agent contexts, not copied source directories.

Local role execution and child creation are sequenced. Each subsequent Sub-task
inherits the current Story source, unless its pinned template explicitly maps a
source (a stale explicit mapping blocks rather than rewinding the checkout).
A canonical-checkout reservation excludes overlapping local execution and remains
held on writer uncertainty. No later serial actor is launched after a launch error.

Candidates remain in the Story checkout even when review blocks. Their presence or
commit is not delivery: independent review, integration verification, combined checks
and Story acceptance must still pass. A changed/dirty checkout blocks source-bound
checks and reviews; it is never silently reset, cleaned or rewound. The adapter never
pushes, deploys, switches host configuration, deletes existing worktrees or performs
global cleanup.
Commands use exact repository-root `task TARGET` actions; no shell evaluation or
search for parent/component Taskfiles. Built-in deterministic actions
`workflow-integrate` and `workflow-snapshot` handle the declared target/source.
A divergent integration candidate returns through repair and must be re-reviewed.

The Director planning result supplies `bindings` and optional `childBindings`, keyed
by Sub-task key. For example, Go and Zig Sub-tasks can select different builders and
code/test reviewers. Specific builders declare `requiredReviews`; the engine rejects
bindings missing these scopes. Other triggered specialists remain the Director's
responsibility. The generic templates do not name languages or specific skills.

## Actor reporting

With `WORKFLOW_EXECUTION_ID`, workers use only:

```bash
workflow assignment
workflow submit /absolute/result.yaml
```

An active Director may additionally use `workflow item show KEY` for its own Story
and that Story's Sub-tasks. It cannot read unrelated issues or mutate issue records;
this bounded interface supplies the requirements behind a key-list planning input.

The result has `state`, `outcome`, optional `reason`, typed `outputs`, and concise
source/scenario `evidence`. It does not set other actors' results or issue status.
Engine-owned inputs/digests, process identity and aggregate gates cannot be submitted
by a worker. Direct assessment steps cannot replace their bound source revision or
work-item criteria, and consumption revalidates their actual leaf inputs. Builder pass means submission; the adapter observes the clean committed
revision rather than trusting a supplied SHA. Reviews cannot mutate assessed source.

A failing review must supply findings and evidence. An unverified result blocks
required gates. Story acceptance returns a map keyed by each acceptance-criterion ID:

```yaml
state: completed
outcome: pass
outputs:
  assessment:
    AC-1:
      outcome: pass
      evidence: Observed the accepted scenario against the integrated revision.
```

Reviewer assignments include engine-owned `reviewEvidence`: producer claims from
the current completed builder workflow, and completed command-check outcomes bound
to the reviewed revision. Claims remain reported assertions, not independent proof
of historical execution. Check records identify their command, source, outcome and
available exit code. Stale-candidate checks and peer-review outputs are not included;
bindings cannot replace this context. Reviewers may perform focused, non-mutating
verification themselves; future engine-owned command steps do not prohibit it.
Missing or insufficient evidence still requires an unverified assessment.
Producer template version 2 exports regression-detection/current-GREEN review
rubrics rather than historical developer chronology. Developers still follow TDD;
reviewers assess authentic failure evidence, pre-fix replay or safe targeted faults.
Unobserved historical ordering alone is not a review blocker when the required
behavior and regression detection are demonstrated. Version 1 templates remain
available for pinned historical runs; changing the rubric requires an explicit
new run with version 2 bindings, not rewriting an earlier assessment.

Optional `findings: []` is valid on pass/unverified submissions. Required findings,
including failure findings, must remain nonempty. An empty list does not turn an
unverified assessment into approval.

The engine checks assessment coverage and source/actor bindings, not the mathematical
truth of an agent's judgment. The executor is not a sandbox against malicious code
running as the same OS user. The filesystem owner is the operator; deliberately
leaving the managed actor interface does not remove that OS-level authority.
Repository Task actions and configured Git filters are trusted executable code.
Owned process groups must quiesce before success; a surviving writer is unverified,
not permission to release its reservation. Git control operations disable hooks and
filesystem-monitor hooks; integration must preserve the exact reviewed commit.

## Templates and data flow

Typed built-in definitions and external skill/custom YAML templates declare typed
inputs/outputs, literal values versus explicit `ref` objects, agent/command steps,
`needs`, `children/forEach`, recovery, completion and (for delivery templates only)
statuses/transitions. Built-ins live in `packages/workflow/src/builtin*.go`; their
former YAML is retained only as compatibility fixtures under `src/testdata/templates/`.

`workflow options` lists supported standard-choice fields. For example,
`workflow options status` returns To Do, In Progress and Done with custom names
allowed. `status-category` is limited to those three Jira categories; `step-kind`
is agent/command. `outcome` lists pass/fail/unverified and declares that null is
also supported. These read-only metadata commands need no repository or store.
Go fields use `StatusName`, `StatusCategory`, `StepKind` and the existing `Outcome`
type, with named constants. Standard choices do not silently replace a custom
workflow's status labels or transitions. A child group may declare
`needs` for prerequisites such as the Director's planning step. Workflow outputs map
internal values to a public interface. Referencing a whole step returns its current
result; this lets failure outputs include observed check results without expression
scripts. References must point to declared producers and prerequisites.

Role bindings expand into independent specific-template runs. The engine aggregates
all required outcomes; it never votes by majority or copies builder approval into
reviewers. Specific agent templates retain their local procedures and add checks;
they cannot remove generic mandatory gates. All generated command steps are required
when that template version is selected, including legacy rubrics formerly marked
applicability-dependent. Choose an explicitly approved specialized version where
needed; do not silently skip absent tools/Task targets.

Follow [stable task descriptions](WORKER.md#stable-task-descriptions): ordinary
execution, review, repair, completion and resume leave descriptions and acceptance
criterion definitions unchanged. Work-item status, run/step results, current
findings/feedback and criterion assessments carry execution state separately.
Only an explicitly approved requirements change permits a description edit, under
normal scope/replanning gates. Do not republish descriptions with progress/handoffs
to recover a run, and do not compact live descriptions automatically.

Template versions and bindings are immutable snapshots per prepared run. Installing
changed content under an existing ID/version fails. Canonical `workItem` (or Runtime
`story`) identifies ownership; unrelated literal artifact keys do not. Preparing
`subtasks` freezes the selected work-item snapshots behind those keys. Summary,
description, hierarchy, links and acceptance changes invalidate relevant results,
including consumed child results. Lifecycle status changes alone do not.

`forEach` owns each child work-item binding and requires distinct keys. Logical
composition is Director-driven; worker workflows execute their own flat procedures
and cannot dispatch child runs/actors. Conflicting status-category mappings fail
closed instead of choosing an arbitrary installed policy.
Repair invalidates the candidate-dependent steps and consumes its configured cycle
budget. Budget exhaustion blocks without waiving checks. Independent reviewers use
fresh contexts and the same frozen Story checkout. The local adapter runs them
serially; it does not require separate source copies or permit overlapping writers.

## Nodes, interruption and compatibility

Each node needs `workflow`, its resources, Git, Task, and Pi for live agents. SSH uses
BatchMode and fixed remote command words; generated context travels over stdin rather
than shell interpolation. `WORKFLOW_NODE` may configure a node's trusted local name.
Only Runtime can place Directors remotely. Workers cannot choose another node.

### Explicit operator recovery

Known-stopped recovery is explicit, stays on the original Director node and preserves
run IDs, pinned rules, valid completed steps and consumed recovery budgets:

```bash
workflow --store /absolute/shared/workflow runtime resume PREVIOUS_EXECUTION \
  --run AFFECTED_DELIVERY_RUN --restart-at build --model PROVIDER/MODEL --rex
```

Find the operands with `workflow run show STORY_RUNTIME_RUN`: follow
`steps.deliver-story.executions` to the current Director execution and
`steps.deliver-story.runs` to its workflow. Follow that run's `children.story`, then
the Story run's `children.subtasks`, to the affected delivery run. Each record lists
its current step IDs and blocker. These names describe the packaged templates;
custom templates expose their own declared IDs.

Choose the earliest affected node (`build` for code repair, `review` to reassess an
unchanged passed build, `snapshot` for fresh combined verification); a declared `children.GROUP` can restart a child group. The
failed/blocked ancestors and dependent results are reassessed. Old execution IDs
remain real historical identities; replacement gets a new execution ID and capability.
Changing an already-dispatched binding plan requires a new run, not silent rebinding.
If repair crosses into an already-instantiated dependent child group, the engine
blocks for an explicit new run/replan rather than reuse old child-input evidence.

For an explicit replan/new scope, release only a positively quiescent Story first:

```bash
workflow --store /absolute/shared/workflow runtime release APP-10 \
  --execution CURRENT_DIRECTOR_EXECUTION
```

Release revokes old capabilities and cancels unfinished runs without deleting their
records. Neither command can prove unknown writers stopped, reset budgets, migrate a
Director, waive gates or steal an interrupted store lock. Operator delivery commands
`runtime start` and `runtime resume` keep stdout as the structured run result.
With `--rex`, the managed Director shows brief role/task and command progress and
a final Story state/outcome in its own pane; no separate Runtime/progress pane is
needed. Its finished result stays readable after actor exit. Planning and workers
use native live Pi UI with no saved session; workers close after verified exit.
Without Rex, summaries go to launching-terminal stderr. Progress is sampled from
published records; fast work may first appear as finished. Existing completed work
is not replayed on resume. Control/transport errors remain unverified, not success.
See [Rex lifecycle and visibility](REX.md).
These commands exit 0 only on pass, 2 for a reported non-pass,
and 1 for a command/control error. `run show` exits 0 when retrieval succeeds, even
for a blocked run; automation must inspect its `state` and `outcome`.

Lost transport is not proof that remote writers stopped. Story/resource ownership
is retained on uncertain exit. Interrupted store locks/pending writes are never
stolen, erased or replayed automatically. Readers also wait for publication to finish
and reject interrupted/busy state rather than exposing an uncommitted snapshot. No automatic restart, takeover, cross-node
migration, retention purge, Jira sync or deployment is implemented. Recovery needing
uncertain external effects must remain blocked, not invent success.

`workflow` is the sole supported orchestration path. The former shell launchers
and compatibility runtime are retired; there is no fallback outside
`WORKFLOW_EXECUTION_ID`. Direct conversational skill work reports to the user,
not a fabricated execution. Existing installed generations, running actors and old
records remain untouched; retirement does not migrate or reinterpret their state.

Skill discovery/rubric metadata is descriptive. Only the versioned engine `steps`,
outputs and completion gates govern execution. Historical versioned templates may
retain ignored compatibility headers, but no old reader or launcher is shipped.
Removing ignored launcher/envelope fields does not change an engine template digest.
See [USAGE.md](USAGE.md) for deployment boundaries.

## Verification boundaries

`task agent-verify-engine` runs race-enabled Go tests, vet and format checks, including
real Git/Task commands, real local actor processes and synthetic agent submissions.
`task agent-build-engine` tests the native Nix package without activation.
`task agent-verify-rex` separately exercises the installed local Rex server using
disposable fixture Stories/sessions, actual tty placement, Ctrl-C and tab closure.
It does not publish existing project state or assess live-model judgment.
Fixture agents do not prove live-model compliance, and simulated remote transport
does not prove connectivity to any particular node. No paid model or live SSH probe
is part of these checks.
