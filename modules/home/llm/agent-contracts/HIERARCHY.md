# Work-item hierarchy and actor boundaries

The work-item hierarchy is **Epic → Story → Sub-task**. Task and Bug are not
additional types. A repository/project is a container, not another issue type.

| Type | Responsibility |
|---|---|
| Epic | Human-owned goal, scope, priorities and success; agents may help draft |
| Story | One accepted outcome with structured criteria and combined verification |
| Sub-task | A bounded deliverable, including implementation, checks, independent review and integration |

Every item has its own stable `key`; `parent` establishes hierarchy. Do not derive
Sub-task keys from Story keys or renumber existing keys. `blocks`/`is blocked by`
control readiness; `relates to` is informational. Parentage/order do not imply a
blocking relationship. Blocking graphs are acyclic. Cross-Story blockers do not
transfer ownership to another Director.

## Actors versus work items

Runtime places Directors across nodes. Each Director owns one Story and supervises
its builders/reviewers locally. Builders and reviewers work on the same Sub-task;
their assignments are not extra issues. A security scan can be a command step,
not necessarily another AI actor.

A Director-specific workflow composes one generic Story delivery run, which owns
logical Sub-task runs. Specific agent-template bindings vary per Sub-task; generic
delivery templates remain language-independent. Composition does not create extra
Directors. Every required reviewer must pass; builder completion means submission.

- `parent`: issue hierarchy.
- `parentRunID`: workflow composition.
- `supervisorExecutionID`: actor supervision.
- `runID`: one pinned workflow run.
- `executionID`: one managed execution; not an issue key or workflow identity.

Sub-tasks integrate into the Story working source. Final Story checks and acceptance
assess the combined result. Explicit template transitions, not process exit, control
issue status. Execution state and pass/fail/unverified outcomes remain separate.

`to-stories` and `write-story` author separate draft Story YAML files under
`.workflow/stories/<KEY>.yaml`, following the [Story-file contract](STORY-FILES.md).
An optional Markdown index is navigation, not an authoritative Story record. Draft
files are not imported engine records or executable workflow templates; publication
requires separate approval/authorization.

PRDs/RFCs are supporting artifacts, not hierarchy/progress levels. `workflow` is
the sole supported orchestration path. Retired runtime records are not Jira issues
or engine stores and are not migrated automatically. See [ENGINE.md](ENGINE.md).
