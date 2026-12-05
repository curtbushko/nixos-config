# Director panes: implementation and source audit

This describes the visibility correction accepted in
`WORKFLOW-20261204-215624`, not a migration of running Stories.
See [decisions](workflow-decisions.md), the [Director skill](../modules/home/llm/skills/director/SKILL.md)
and the [Rex contract](../modules/home/llm/agent-contracts/REX.md).

## What appears where

| Surface | Contents | Lifetime |
|---|---|---|
| Existing caller terminal | Runtime invocation and structured aggregate run result/errors | Owned by the caller; no extra progress tab is required |
| Director tab in the Story session | Native Pi planning responses/tools/results; then brief worker/check/integration updates and final Story outcome/blocker | The actor exits; its finished result pane stays readable until the user closes it |
| Each builder/reviewer/acceptance tab | That actor's native Pi responses, tool calls, results and errors | Closes only after verified actor/owned-process exit |
| Workflow store | Assignments, structured submissions and authoritative current execution/run/evidence records | Independent of terminal lifetime; no Pi conversation transcript or activity journal is added |

A remaining Director result tab is not a live Director or permission to take over.
Unknown writers still block recovery and are not automatically closed.
Rex supplies its own normal screen/scrollback; disabling workflow/Pi transcript
files does not promise that Rex or an external provider never retains anything.

## Runtime lifecycle

1. `runtimeCommand` in `operator.go` creates the Runtime execution in the caller's
   existing context. With Rex, it does not duplicate progress on caller stderr.
   It still returns structured JSON and the established delivery exit status.
2. `launchRex` in `rex.go` reuses the Story session or creates one when absent.
   It creates a role/execution-ID tab and starts the internal terminal bridge.
   Nix names the executable `.workflow-wrapped`; that process is required plumbing,
   not an extra status agent. Explicit actor titles identify its terminal.
3. The bridge transfers the actual terminal to a directly supervised managed actor.
   The anonymous capability pipe, parent-death lifeline and quiescence checks stay
   in force. The engine, not the bridge or a shell, owns the real agent process.
4. The Director's planning step runs native Pi on that foreground terminal.
   `pi_ui.go` selects regular TUI mode for Rex, preserving visible planning output
   when Pi exits. `--no-session` remains independent of this rendering choice.
   Headless execution retains one-shot print mode.
5. Only the packaged `pi-actor-ui.mjs` lifecycle extension is explicitly enabled;
   discovered extensions remain disabled. It waits for `agent_settled`, not the
   earlier `agent_end`, so automatic recovery can finish. An abort, missing final
   response, provider error or token-limit response exits nonzero even if an actor
   already wrote a passing submission. The engine still checks the submission and
   actual process exit independently.
6. After planning, the model process exits. The managed Go Director process keeps
   driving the pinned child workflows; it is not a continuously thinking model.
   `reportDelivery` in `progress.go` samples authoritative records for short role,
   task and command-step summaries. `actorConsole` serializes these writes with
   native planning rendering. Worker tool details stay in their own terminals.
   Foreground control returns to the supervisor so Ctrl-C still reaches it.
7. The Director prints its actual Story state/outcome and concise blocker. Its
   actor exits and the parent verifies physical quiescence; Runtime separately
   settles the enclosing dispatch. Worker panes close; the Director result stays
   readable. Actor panes no longer receive a full internal run-JSON dump.
8. Explicit recovery uses a fresh Director execution/tab in the same Story session.
   Completed work/statuses are not replayed. Prior Director result tabs may remain,
   but old processes are not resumed and unknown writers cannot be stolen.

## Skill and workflow rescan

The Director skill, all Go/Node/Zig team entry points, Go example and shared
ENGINE/REX/USAGE/communication contracts now agree on these boundaries:

- Invoke Runtime in the existing caller context, not a new Runtime/progress tab.
- Show native actor activity live without saving sessions.
- Show short coordination and final results in the Director pane.
- Keep a stopped Director result readable; clean up verified-stopped workers.
- Preserve independent reviews, source gates, machine submissions and ownership.

The rescan found and corrected older blanket statements that all stopped actor
windows close, and the previous direction to publish Rex summaries in the launching
terminal. Static skill checks cover 53 active declarations and unchanged pinned
workflow/template payloads. No template gate/version or existing workflow record
was rewritten to implement this UI correction.

## Verification and limits

- `task agent-verify-engine`: complete race-enabled Go suite, vet, formatting,
  script checks and seven Pi lifecycle unit/process cases passed.
- `task agent-verify-contracts` and skill-authoring contract checks passed.
- `task agent-build-engine`: native Nix package suite and install checks passed.
- `task agent-verify-pi-ui`: actual installed Pi on test-owned PTYs with a
  loopback-only synthetic provider passed both native rendering/delivery and an
  incomplete response after a passing submission. No saved Pi session files were
  found. This is not paid-model judgment/compliance evidence.
- `task agent-verify-rex`: the built package passed isolated live Rex delivery,
  session reuse, Ctrl-C and tab-close scenarios, including capture of the retained
  Director coordination/final result. Only fixture sessions were created/closed.

Existing project sessions, running actors and the active installed generation were
not replaced. Existing runtime-progress tabs were not closed: doing so during a
run could cancel the actual Runtime. Use the rebuilt package for the next approved
run, or activate it only through a separately authorized configuration change.
