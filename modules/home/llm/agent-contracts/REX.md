# Supervised Rex launch

## Supported invocation

From the **assigned Director node**, with an already prepared clean Story checkout,
approved items and a prepared `runtime-dispatch` run:

```bash
workflow --store /absolute/project/.workflow runtime start RUN \
  --model PROVIDER/MODEL --rex
```

Use the rebuilt binary explicitly if the installed `workflow` lacks `--rex`.
Preparation/publication is separate authorization; this command does not authorize
creating a new tracker, importing draft scope, making a checkout or activating
configuration. `targetNode` must match the trusted local node name (`hostname -s`,
or the existing `WORKFLOW_NODE` override). `sourceRevision.repository` and
`integrationTarget.repository` identify the same prepared **Git worktree root**.
Component subdirectories are rejected, not treated as separate checkout leases;
symlink aliases resolve to the same root and distinct linked worktrees stay distinct.

The installed `rex` must be on PATH and connect to a same-user **local Unix**
server. The engine does not start/restart Rex, select a client app, use a remote
Rex server, move a Director, or fall back to headless execution. The existing
non-Rex local/SSH transport remains available to other explicit operator workflows;
it does not meet the Go/Node/Zig team skills' Rex requirement.

The engine reuses the Story's existing session and creates a Story-key session
only when none exists. A new session's initial tab is `director EXECUTION_ID`;
reuse creates a fresh Director tab in the same session, not a second session or
another copy of the previous process. Every supervised worker, including each builder,
reviewer and acceptance actor, gets a separate `ROLE EXECUTION_ID` tab in that
session. Logical child runs and engine-owned command checks are not extra agents.
Tabs use the one canonical prepared checkout and remain serial. Workers close only
after confirmed actor/owned-process quiescence, including failed/cancelled workers.
The Director pane displays brief role/task and check/integration progress followed
by the final Story state/outcome and any concise blocker. Its terminal remains
readable after verified exit; the actor itself has stopped. The user can close the
finished result pane. No separate Runtime/progress tab is needed or created by the
engine. Invoke Runtime in the caller's existing context, not `rex run`/`window new`.
Runtime stdout remains the structured run result, not a stream of worker details.
Only recorded worker panes are closed, preserving unrelated user-added panes.
Unknown process state remains blocked and is not automatically closed. A cleanup
RPC failure emits a warning without changing delivery evidence or replaying work;
already-closed panes/sessions count as cleaned up. Creating a session does not
select it in a Rex client app.

## Supervision and evidence

Rex runs an internal terminal attachment, not another Director or a detached
writer. A private owner-only Unix rendezvous transfers the actual terminal device
to the engine. The attachment relinquishes its controlling terminal; the engine
starts the managed actor as its own direct child/session leader with that tty,
and runs the assigned agent in its foreground process group. Tests verify actual
actor-to-engine OS parentage as well as controlling/foreground tty identity. These are actual
actor terminals, not output-only cosmetic tabs. `.workflow-wrapped` is Nix's internal
executable name: the Rex child is its terminal bridge, not another reporting agent.
Tabs and terminal titles identify their actor; the bridge remains necessary for
supervision even though it does not supply the visible Pi interface.

Generated capability context travels through a bounded anonymous pipe, not Rex
arguments, terminal input, shell interpolation or a context file. The same pipe
is a supervisor-death lifeline. Managed actors still validate the capability,
actor, run, node, starting state and execution-bound terminal placement. Current
execution records expose `rex.server`, `sessionID`, `windowID` and `blockID` for
inspection; these fields confer no authority.

Rex actors use Pi's native terminal UI in regular/scrollback mode, not `--print`.
`--no-session` disables conversation persistence independently of live rendering.
Only the packaged `pi-actor-ui.mjs` extension is explicitly loaded while discovered
extensions remain disabled. It requests orderly shutdown at `agent_settled`, after
automatic recovery/queued work, and preserves a nonzero exit on abort, provider
error or incomplete response. Submission still does not replace process-exit gates.
The planning UI exits before the Director continues driving the workflow; concise
coordination writes are serialized with it rather than corrupting native rendering.
Workers have their own live Pi interfaces; the Director does not mirror their tools.
No complete run JSON is dumped into actor panes.

The engine waits for its real child and probes its owned process group. It does
not treat the short-lived Rex CLI, terminal closure or a worker's submitted result
as proof of quiescence. Pi's UI handles its normal abort keys; after its process
group exits, foreground control returns to the supervisor so Ctrl-C still reaches
the Director during checks/coordination. Tab/bridge closure
requests cancellation through the engine; Runtime death closes the lifeline and
cancels the managed actor. Cancellation and unknown exits cannot approve delivery.
Terminal completion also checks recorded execution/descendant uncertainty, not
only the controller's own process group. Surviving or unverified writers retain ownership/reservations and block subsequent
writers or replacement. No automatic restart/retry/takeover is added.

Placement responses are checked before starting a writer. An ambiguous response
can leave a failed terminal attachment but never starts an actor or triggers a
retry. Rex versions that omit `REX_SESSION` on the initial terminal are supported:
the creation response binds its returned session to the verified full block ID;
the engine supplies the resulting canonical environment to the actual actor.

Frozen-source checks, independent review gates, exact root Task checks and guarded
acceptance remain unchanged. Final Story source observation and Done publication
also use the same canonical checkout lease as dispatch, including symlink aliases.
Admission performs only filesystem root-marker/canonical-path checks; it never
launches a Git subprocess before acquiring the checkout fence. Git's actual root
and clean revision are checked afterward under that fence. An uncertain Git probe
retains the execution's uncertainty and checkout exclusion, preventing other
Stories from starting source probes or writers there. Child-source inheritance
and final acceptance share that canonical target fence; post-command validation
preserves wrapped uncertainty rather than converting it into a known failure. Redirected Git roots are
rejected before agent execution. This fences engine-admitted writers, not arbitrary
same-user Git/filesystem changes.

The owner-controlled filesystem and same-user processes remain the trust boundary,
not an OS sandbox. Agents retain their existing operator environment/capability.
Actor output is shown in its tty; Rex has its own normal screen/scrollback. The
engine creates no transcript/log files and Pi still uses `--no-session`. Do not
print credentials/capabilities. Closing a failed tab does not erase engine state.

## Recovery

Known-stopped recovery remains explicit and keeps the original node/runs/budgets:

```bash
workflow --store /absolute/project/.workflow runtime resume PREVIOUS_EXECUTION \
  --run AFFECTED_DELIVERY_RUN --restart-at build --model PROVIDER/MODEL --rex
```

A Rex-backed Director cannot be resumed without `--rex`. Explicit replacement
prefers the live full session ID recorded for its previous Director. Otherwise,
selection prefers an unambiguous live session referenced by this engine's Story
executions on this node/server, then an unambiguous exact Story-label match.
Session lookup failure or ambiguous matches never trigger another session creation.
If the old session was actually deleted and no other matching session exists, a
new session is created. Replacement always gets a new execution/capability/tab;
it never resumes an old process. Finished workers still close automatically; old
Director result panes can remain, but do not represent active owners/processes.

For legacy duplicate sessions or an explicit placement choice, add:

```bash
workflow --store /absolute/project/.workflow runtime resume PREVIOUS_EXECUTION \
  --run AFFECTED_DELIVERY_RUN --restart-at build --model PROVIDER/MODEL \
  --rex --rex-session session:FULL_ID
```

The selected ID must be live and either referenced by this engine's Story records
or named exactly for that Story. The same option is available on `runtime start`.
Selecting a session changes UI grouping only, not ownership, node, checkout, scope,
recovery budgets or acceptance. Session metadata must include the protocol's
required string ID/label fields. Rex explicitly permits a null collection as its
empty-list encoding; missing fields or null entries/labels are rejected.

Lookup is rechecked before placement. Rex does not provide an atomic unique-label
lookup/create operation: external manual changes can still race a lookup. Engine
Story claims serialize engine-owned Directors; observed ambiguity blocks rather
than creating or retrying. Existing duplicates and unrelated panes are never
merged or closed by session selection. Unknown writers still block recovery;
session reuse is not permission to take over. See [engine recovery](ENGINE.md).

## Verification and rebuilding

From the nixos-config repository root:

```bash
task agent-verify-engine
task agent-verify-skills
task agent-verify-rex
task agent-verify-pi-ui
task agent-build-engine
```

`agent-verify-rex` is opt-in live validation: it creates isolated temporary fixture
Stories/checkouts/stores and closes only their own Rex sessions. Its fixture agents
exercise a complete delivery, actual controlling/foreground terminals, Ctrl-C and
tab closure, not live-model judgment or any existing project's state. Normal engine
tests use test-owned PTYs and cover supervisor hard death, uncertain writers,
malformed/lost placement, capability rejection, pass-submission followed by nonzero
agent exit, review mutation and Git-root checkout fencing.
The fake-server PTY fixture is Linux-specific; native live Rex testing is separate.
`agent-verify-pi-ui` uses installed Pi, test-owned PTYs and a loopback-only synthetic
provider. It checks native responses/tool output, engine completion and absence of
saved sessions, not paid-model compliance. It does not touch existing Rex sessions.

`agent-build-engine` prints a Nix store package path without activation. Use
`/nix/store/PRINTED-workflow-0.1.0/bin/workflow` explicitly for the approved run;
the package supplies its matching skill resources. Rex and Pi must be installed
separately. To repeat live validation against that exact installed package, use:

```bash
WORKFLOW_TEST_BINARY=/nix/store/PRINTED-workflow-0.1.0/bin/workflow task agent-verify-rex
```

No flake-lock update, state migration, model run, host/Home Manager
switch, commit or deployment is implied. Updating the default binary/deployed
skills later requires separately authorized normal configuration activation.
