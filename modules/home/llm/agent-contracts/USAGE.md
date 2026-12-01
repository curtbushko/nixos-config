# Legacy current-state ownership and enforced validation

For new Story delivery, use the [workflow engine](ENGINE.md) and the `director`
skill. The commands below preserve isolated legacy assignments only. They do not
migrate live records or implement the new Jira-shaped work-item model. Within
`WORKFLOW_EXECUTION_ID`, use only the engine reporting protocol.

The owners remain dispatcher → coordinator → direct skill agents. No nested
coordinator, history store, transcript, command log, receipt archive or schema version.

Use the [Epic → Story → Sub-task hierarchy](HIERARCHY.md). In the executable
interfaces below, `task` is the compatibility name for a Sub-task or generic skill
assignment, not a separate Jira issue type. Command names and field keys are unchanged.

A **Sub-task** defines what to do; a **skill** explains how to do it well; a **criterion**
defines how the completed result is validated. Criteria declare `validation.kind`:
`command`, independent `review`, or coordinator `state`. Review criteria include a
method and pass condition. The runtime enforces who can produce each result.

## Standard repository-root commands

Every command criterion contains its exact `validation.command`. All languages,
builders and reviewers use the same Task entry point for the corresponding check:

| Validation | Exact command |
|---|---|
| Build / compilation | `task build` |
| Lint / ShellCheck / skill structure, word budgets and links | `task lint` |
| Formatting / shfmt, without writing changes | `task fmt-check` |
| Unit tests / independent test validation | `task test` |
| Evaluation / safe configuration checks | `task check` |
| Integration | `task test:integration` |
| Runtime | `task test:runtime` |
| BDD | `task test:bdd` |
| Artifact / install / upgrade behavior | `task test:artifacts` |

These targets belong to the repository's root Taskfile. The Taskfile owns tool
selection, paths and language-specific details. Agents do not replace them with
native commands, add directory arguments or use a component's Taskfile. Missing
root Taskfiles, targets or tools fail validation; there is no directory search or
fallback. Code-coverage metrics are not completion criteria.

## Dispatcher

```sh
agent-dispatch --repo "$REPO" coordinator start --assignment-file "$PLAN" \
  --run coordinator --provider process --model PROVIDER/MODEL
agent-dispatch --repo "$REPO" coordinator status --run coordinator
agent-dispatch --repo "$REPO" coordinator collect --run coordinator --wait 30s
```

The state root defaults to `$XDG_STATE_HOME/agent-current` (or
`$HOME/.local/state/agent-current`). Existing records are not implicitly migrated,
replaced or activated. Managed execution is headless process mode with an in-memory
Pi session and discarded output. The dispatcher sees only its coordinator, not
child registries or counts. Managed command packages include Task.

## Coordinator

```sh
agent-coordinate init --builders 1 --reviewers 2 --gates 1 --cpu 2 --memory 2
agent-coordinate task add --task feature --skill go-developer \
  --approval-file "$PLAN" --description-file "$BRIEF" --owned-path src \
  --language go --acceptance 'behavior=The accepted failure scenario returns the documented error' \
  --gate 'task test:integration'
agent-coordinate dispatch --task feature --run builder --model PROVIDER/MODEL
agent-coordinate collect --wait 30s
agent-coordinate accept --run builder
agent-coordinate dispatch --task feature --skill go-code-reviewer \
  --run code-review --model PROVIDER/MODEL
agent-coordinate collect --wait 30s
agent-coordinate accept --run code-review
# Dispatch, collect and accept go-test-reviewer and every required specialist too.
agent-coordinate integrate --task feature
agent-coordinate task complete --task feature
```

Sub-task creation automatically binds template commands for the builder and required
reviewers. No per-project command configuration is needed. The optional
`--validation SKILL.CRITERION=COMMAND` assertion must exactly match the template;
it cannot override it. Integration `--gate` values must also be root Task targets,
without flags, paths, shell operators or native-command substitutions.

`--not-applicable SKILL.CRITERION=REASON` is allowed only for command criteria marked
optional by the template. It records explicit applicability configuration, not a
command pass. Missing required targets/tools/access never justify a waiver.
Changed Sub-task inputs require fresh work; do not alter uncertain running assignments.

Each `--acceptance ID=OBSERVABLE_OUTCOME` becomes a fresh reviewer criterion under
`acceptance.task.ID`. Required reviewers also receive the producing skill's judgment
rubrics under `acceptance.skill.ID`. Sub-tasks with judgments cannot omit independent
review. Select scopes with the necessary expertise; affected languages retain
separate code/test reviewers. A new builder invalidates old review acceptance.

Accept builder submission only after actual successful exit and source-bound local
checks; then dispatch fresh reviewers. Failed reviews require fixes, not waivers.
Integrate after required reviews pass and writers stop; complete only after actual
delivery. Coordinator `check --criterion ID` derives state, rejecting manual results.
`finish` revalidates delivered state. Keep one current Sub-task/role slot. Never replace
live/unknown owners. Resource limits govern admission, not OS memory isolation.
Parallel Sub-tasks require nonoverlapping ownership/resources and delivered prerequisites.

## Direct workers and reviewers

```sh
agent-work assignment
agent-work criteria
agent-work start
# Commit the candidate first; the coordinator collects and grants capacity.
agent-work capacity request --wait 0s
agent-work run-check --criterion build
agent-work capacity release
agent-work finish
```

Use IDs returned by `criteria`; their definitions show exact Task commands. The
runner executes them from the assigned repository root with isolated stdin and
discarded output. Different commands and manual command passes are rejected.
Results bind to unchanged clean committed source, assignment and template.

Builder `finish` submits source after local executable validation. Judgment criteria
remain null for independent review. Reviewers get fresh role, producing-skill and
Sub-task criteria. Only reviewers assess review-kind criteria:

```sh
agent-work check --criterion acceptance.task.behavior --result pass \
  --note 'src/example.go:42 and TestFailure: observed the required error'
```

Assessments require a concise source/scenario reference and observed result. They
remain judgments, not mechanical proof of truth. `pass`, `fail`, `unverified` store
true, false, null; optional exclusions store `not-applicable` with the bound reason.
Reviewers cannot finish with null criteria. Assessed false results permit review
completion but block delivery. Use `block --note TEXT` for missing verification and
`start` once resolved. Never fabricate execution or a passing result.

Only current outcomes, source/command bindings and concise reasons are retained.
No output logs, reports or activity histories. Requested code, PRDs and designs are
normal project work products. `--expect SEQUENCE` guards current updates. Interrupted
commands/locks fail closed: no automatic rerun, takeover, release or duplicate launch.

## Verification and limits

`task agent-verify-ownership` checks synthetic workflows, enforcement, independent
assessment, current-only retention and native packages without paid models. It does
not establish live-model compliance, OS isolation, full-host compatibility or
activation. A root Task target must actually validate the advertised outcome; the
runtime cannot certify a misleading Taskfile. API enforcement is not a sandbox
against malicious same-user filesystem edits. Existing historical artifacts remain
untouched; no retrospective purge is implied.
