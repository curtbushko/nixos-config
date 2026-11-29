# Current-state agent ownership

Three commands own separate responsibilities:

- `agent-dispatch`: only the current coordinator's runtime and status.
- `agent-coordinate`: current task relationships, direct assignments, resource
  admission, independent review and acceptance.
- `agent-work`: the assigned skill's current state and template checkbox results.

Every dispatchable skill declares its independently customizable `criteria` in its
`workflow.template.json`. References/aliases explicitly resolve another skill.
Criteria declare executable commands, independent review rubrics or derived state
validators. Builders run approved source-bound checks and submit clean source;
judgment criteria remain pending for independent reviewers. Reviewers receive fresh
role, producing-skill and task acceptance criteria. Submission is not acceptance.

`current.sh` implements the bounded current-state protocol; `validation.sh` enforces
fixed repository-root Task commands, current source identity and independent
assessments. All command templates specify the same Task target for each validation;
no directory-specific substitutes or per-project command bindings. Code-coverage
metrics are not completion criteria. `execute.sh` launches
headless managed processes with `--no-session` and no stdout/stderr activity log.
`notifications.mjs` emits pointer-only wakeups from a current marker; it keeps no
event list. There is no action history, receipt archive or per-update snapshot store.

Read [commands](USAGE.md), [direct work](WORKER.md), [reviews](REVIEWING.md) and
[communication/retention](communication.md). Historical designs and preexisting
records are preserved separately, not interpreted as current requirements or migrated.
No source change activates installed configurations or replaces a running agent.
