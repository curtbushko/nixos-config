# Workflow engine

## Authority and scope

Implementation is authorized by the user's request to implement the accepted decisions
from the 2026-11-29 design discussion. Jira synchronization is excluded. Existing live
records are not migrated. Source installation does not activate a host configuration.
`workflow` is the sole supported orchestration path under `WORKFLOW-20261203-204414`;
the former shell launchers/runtime are retired, not fallback interfaces. Historical
verification below remains dated evidence, not current instructions to use those tools.

The authoritative decisions are indexed in [the decision register](workflow-decisions.md).
This document distinguishes the accepted design from the operational implementation
choices and verification evidence below.

## Record boundaries

- Work items: independent `key`, `issuetype` (Epic, Story, Sub-task), `parent`,
  `summary`, `description`, `status`, structured acceptance criteria and typed issue links.
- Templates: immutable, versioned definitions (typed Go built-ins and skill/custom
  YAML), typed inputs/outputs, explicit references,
  agent/command steps, prerequisite DAG, child composition, recovery and completion gates.
- Runs: pinned template and bindings, resolved inputs, parentRunID, current step/group
  results and budgets. Execution state and outcome are distinct from issue status.
- Executions: executionID, runID, actor, role, node and supervisorExecutionID.
  Process/provider information is runtime data, not work-item data.

One Director owns one Story. Runtime places/supervises Directors; Directors supervise
local builders/reviewers. Generic delivery templates do not select languages. Directors
bind specific versioned agent templates per Sub-task; all required reviewers must pass.
Generic requirements cannot be waived by a binding. A builder's success is submission,
not acceptance. Sub-task delivery includes integration into the Story working source;
Story acceptance verifies the combined result. Integration is not deployment/release.

## Operational implementation choices

The engine is a Go application, not an alternative repository scripting language.
Its five standard orchestration definitions are concrete Go struct values in
`packages/workflow/src/builtin*.go`, not Home Manager resources or embedded YAML.
The pinned `yq` tool normalizes external skill/custom YAML only; the Go standard
library handles built-in definitions, typed validation, persistence and execution.
Repository automation remains Bash. `workflow options [FIELD]` exposes standard
status/category, step-kind and outcome options without opening a store. Status
names remain extensible; Jira status categories and step kinds are validated.
Compatibility fixtures assert unchanged version-1 definition digests, not a live
migration or silent template replacement.

A shared, owner-controlled filesystem store provides one atomic current-state database
and exclusive mutation lock. Nodes running Directors must access the same store;
independent stores are independent engines, not distributed replicas. Filesystem atomic
rename/exclusive directory creation are prerequisites. Interrupted locks are never
stolen or removed automatically. No activity journal or transcript is introduced.

Templates and input snapshots are content-bound. Role bindings are version-pinned.
Required outputs depend on outcome; failed assessments can publish findings. Invalid
references, types, cycles, missing reviewers and stale results fail closed.

Selected Sub-task intent is snapshotted at preparation. Scope includes summaries,
descriptions, hierarchy, links and acceptance criteria, but not lifecycle status.
Consumers revalidate their complete current child/result tree. Generic role bindings
cannot replace inherited source/scope inputs. Review sets run in separate bounded
contexts. The local adapter uses one prepared Story checkout for the Director,
builders, reviewers, command checks and replacement executions; it creates no
per-execution source worktrees. Local roles and logical child delivery advance
serially, with canonical-checkout reservations preventing overlapping execution.
Later Sub-tasks inherit current Story source. Rejected candidates remain in the
working checkout without being accepted or marked delivered. Dirty/stale source
blocks; no automatic checkout reset, rewind or cleanup is introduced.

Declared resources apply to both direct actions and expanded role steps. Git and
actor/command processes use owned process-group supervision. Surviving writers keep
reservations and propagate uncertainty to their supervisors. Story finalization
fences the target through its source observation and guarded status commit.

Explicit operator recovery is limited to known-stopped, same-scope, same-node
replacement, with the same workflow runs and pinned rules. It invalidates selected
steps/dependents without resetting budgets. Crossing an already-dispatched dependent
child group, including inside a recursively restarted group, blocks for explicit
new-run replan rather than reuse stale child-input evidence. Explicit known-stopped release permits a
new run/replan while retaining prior records. Unknown writers and interrupted locks
still require external reconciliation; there is no force/takeover command. Human
Epic status changes are explicit operator actions, not machine acceptance of a Story.

Story claims and writable-resource claims are engine metadata. A lost connection is
not proof of exit. No implicit restart, takeover, migration or deployment is permitted.
The engine enforces its API and source bindings; it is not a sandbox against malicious
code running as the same OS user. Command/agent runners receive bounded assignment
context, not ownership of unrelated records. Tests use isolated repositories and fake
agent adapters; no live remote node or paid model is needed for deterministic checks.

## Director terminal visibility

The current [Director pane analysis](director-panes.md) traces native Pi planning,
worker output, concise coordination, final-result retention and the internal
terminal bridge. Accepted correction `WORKFLOW-20261204-215624` separates live
visibility from saved history: no separate Runtime/progress pane is required,
and the stopped Director result remains readable while verified-stopped workers
close. Existing running executions are not retrofitted or replaced.

## Verification

Implementation lives in `packages/workflow/src`; the Nix package is
`packages/workflow/default.nix`. `task agent-verify-engine` checks race-enabled tests,
vet and formatting; `task agent-build-engine` runs the complete test suite in the
native package build.

Verified 2026-11-30 02:52 EST:

- All 72 named Go tests pass with race detection; vet and Go formatting pass.
- Native Nix build runs the full Go suite and installed-wrapper checks successfully.
- Installed public interfaces bootstrap/list packaged templates under a clean
  environment; runtime closure and Linux/Darwin enable/disable evaluation pass.
- Legacy skill/current-state/retention/ownership checks, ShellCheck/shfmt and
  whitespace checks pass. No legacy live records were migrated.
- Final independent code re-review found no remaining blocker in its assessed scope.
  Architecture, packaging and usability reviews informed the implemented fixes.

Final independent security re-review is **unverified**: the review service blocked
that request. No security acceptance is claimed. Earlier independently identified
binding, lifecycle and process-termination defects were reproduced and fixed, but
that does not replace a final independent security verdict.

Tests include real local Director/worker processes with synthetic agents, mixed Go/Zig
bindings, real Git/Task operations, and the real SSH-launcher path through a local
fake SSH executable. These do not prove live-model compliance, real-node SSH access,
shared-filesystem behavior across physical hosts or Darwin execution. No configuration
activation, live-record migration or Jira synchronization is part of this work.

### Reviewer-gate correction verified 2026-11-30 16:01 EST

Accepted correction `WORKFLOW-20261130-154241` retains developer TDD while exported
version 2 producer rubrics gate review on regression detection and current GREEN,
not historical execution order. Version 1 definitions and assessments are preserved.
Regression tests verify this separation and unchanged developer criteria, command
steps and required review scopes. Full race/vet/format checks, static skill contracts
and the native Nix package/install checks pass.

A fresh-context live Go revalidation using `openai-codex/gpt-6.1-sol`, run
`hello-world-review-gate-20261130-155030`, completed with outcome pass and exit 0.
All four independent reviews, integration verification, combined checks and Story
acceptance passed against unchanged candidate `6a309e920d1efd4f8cad0b9f429768ef98a81937`.
Story HELLO-2 and Sub-task HELLO-3 are Done; Epic HELLO-1 remains human-owned/To Do.
The earlier code assessment remains unverified. The run used one prepared checkout
and created no per-execution worktrees. This is one live Go smoke scenario, not
behavioral validation of every language or a broad model-reliability study.

### Typed built-ins verified 2026-11-30 17:53 EST

The five generic workflows now live as Go struct definitions inside the tool.
Compatibility tests confirm byte-equivalent normalized content/digests against the
former version-1 YAML (kept only as tool-owned test fixtures). Standalone bootstrap
works without external tools or orchestration directories; standard field choices
are available through `workflow options [FIELD]` without a repository or store.
Custom status labels remain valid, while invalid categories are rejected.

Full race/vet/format checks, native Nix build/install checks, Nix formatting,
ShellCheck/shfmt, static skill contracts and native public-interface packaging
checks pass. Real-process synthetic-agent delivery tests use the typed built-ins.
The newly built binary reads the existing hello-world run as completed/pass and
Story HELLO-2 as Done without migration. No host activation or new live-model
execution was performed for this refactor.
