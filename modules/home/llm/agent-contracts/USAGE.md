# Supported orchestration

Use `workflow` for all orchestrated delivery. The [engine guide](ENGINE.md) contains
record examples, ownership, command gates and recovery; [REX.md](REX.md) covers
supervised terminals and Story-session reuse.

## Operator

Prepare one clean Story checkout, approved work items and an explicitly pinned
Runtime request. Draft Story files are not approval or publication.

```bash
workflow template bootstrap
workflow item put .workflow/work-items.yaml
workflow run create .workflow/story-run.yaml
workflow runtime start story-run --model PROVIDER/MODEL --rex
workflow run show story-run
```

The store defaults to repository-root `.workflow/`. Multiple nodes must share the
same store, not create independent node-local engines. Runtime owns Director
placement. One Director owns one Story and supervises workers on that node;
local workers/checks use the same Story checkout sequentially.

Run Runtime in the caller's existing context; do not wrap it in `rex run` or create
a separate Runtime/progress tab. Runtime creates the Director/worker tabs itself.
The Director pane shows live planning, then concise coordination and a final result
that stays readable after its process exits. Worker panes show live Pi tool activity
and close after verified exit. No Pi session transcripts are saved. The internal
`.workflow-wrapped` terminal bridge is not an extra agent or progress UI.

Recovery is explicit: use `workflow runtime resume` only after established
quiescence, preserving pinned runs and budgets. Rex-backed recovery keeps `--rex`
and reuses the Story session; ambiguity requires `--rex-session FULL_ID`.
Use `workflow runtime release` for an authorized replan, never to steal unknown
writers. See the engine guide for exact execution/run/restart operands.

## Actor

```bash
workflow assignment
workflow submit /absolute/result.yaml
```

Follow the assignment's typed output contracts and [WORKER.md](WORKER.md).
Builders submit candidates; independent reviews, integration and combined Story
acceptance remain separate. A process exit, passing check or submitted result alone
does not establish delivery. Direct conversational skill use reports to the user
without inventing a managed execution.

## Retirement and deployment

`agent-dispatch`, `agent-coordinate` and `agent-work` are retired, not aliases to
`workflow`. Their state is not an engine store; do not reinterpret, migrate or delete
it automatically. Existing installed generations and running agents remain untouched.
An old binary on PATH does not acquire new behavior from repository source edits.

Build without activation using `task agent-build-engine`; invoke the printed package's
`bin/workflow` explicitly until a separately authorized configuration activation.
Home Manager activation deploys canonical skills and removes retired command packages
from the new generation. It does not update already loaded agent instructions.

## Verification

- `task agent-verify-skills`: declarations, active guidance and unchanged template payloads.
- `task agent-verify-engine`: race-enabled Go contracts, process/source gates, fixtures and Pi lifecycle unit tests.
- `task agent-verify-pi-ui`: installed Pi UI with test PTYs and a local synthetic provider; no paid model or live project.
- `task agent-verify-ownership`: workflow contracts and native/cross-platform packaging checks.
- `task agent-build-engine`: native package tests/install checks without activation.

Do not use this repository's root `task test` for engine validation: it can activate
host configuration. These checks do not prove paid-model compliance or physical
remote-node execution. No activation, live project publication or agent replacement
is authorized by validation.
