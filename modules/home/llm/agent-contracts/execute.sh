#!/usr/bin/env bash
set -euo pipefail
OWNER=launcher
for tool in jq dirname sleep bash; do command -v "$tool" >/dev/null || {
	printf 'Required launcher tool missing: %s\n' "$tool" >&2
	exit 1
}; done
AGENT_CONTRACT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
export AGENT_CONTRACT_ROOT
# shellcheck source-path=SCRIPTDIR
# shellcheck source=current.sh
source "$AGENT_CONTRACT_ROOT/current.sh"
context_file="${1:?context required}"
ROOT="$(jq -er .root "$context_file")"
agent_assert_path "$context_file"
context="$(agent_json "$context_file")"
directory="$(dirname "$context_file")"
# This is a bounded startup-publication gate, not task/session/log polling.
for ((attempt = 0; attempt < 120; attempt++)); do
	[[ ! -f "$directory/startup.json" ]] || break
	sleep 0.25
done
[[ -f "$directory/startup.json" ]] || agent_fail 'startup identity was not published; writer remains stopped'
launch="$(agent_json "$directory/launch.json")"
PATH="$(jq -r .path <<<"$launch")"
export PATH
AGENT_BIN_DIR="$(jq -r .binDir <<<"$launch")"
export AGENT_BIN_DIR
AGENT_SKILL_ROOT="$(jq -er .skillRoot <<<"$launch")"
export AGENT_SKILL_ROOT
AGENT_ROLE="$(jq -r .role <<<"$context")"
export AGENT_ROLE
AGENT_CONTEXT_FILE="$context_file"
export AGENT_CONTEXT_FILE
AGENT_RUN_ID="$(jq -er .runID <<<"$context")"
export AGENT_RUN_ID
cd "$(jq -r .worktree <<<"$launch")"
runner="$(jq -r .runner <<<"$launch")"
code=0
if [[ -n "$runner" ]]; then
	bash "$runner" || code=$?
else
	command -v pi >/dev/null || agent_fail 'Pi unavailable on the saved launch PATH'
	run="$(jq -r .runID <<<"$context")"
	prompt="Use the generated context $context_file. You are a $AGENT_ROLE. Read the ownership contract and your assignment once. Use only the ownership scripts for states and reporting; never hand-edit state JSON. Preserve direct ownership and do not repeat JSON payloads in conversation. Do not create activity logs, transcripts, command traces or historical reports. Keep only current state and concise requirement/acceptance outcomes; code and requested work products are not activity logs."
	args=(--no-extensions --no-mcp --tools "read,edit,write,bash" --extension "$AGENT_CONTRACT_ROOT/notifications.mjs" --extension "$AGENT_CONTRACT_ROOT/no-history-tools.ts" --no-session --name "$run" --model "$(jq -r .model <<<"$launch")" --thinking "$(jq -r .thinking <<<"$launch")" --no-skills)
	if [[ "$(jq -r .provider <<<"$launch")" == process ]]; then args+=(--print); fi
	if [[ "$AGENT_ROLE" == skill ]]; then
		skill="$(jq -r .skill <<<"$context")"
		args+=(--skill "$AGENT_SKILL_ROOT/$skill/SKILL.md")
		prompt+=" Read $directory/assignment.json and $AGENT_SKILL_ROOT/$skill/$skill.template.yaml. Perform only this assignment. Read agent-work criteria and WORKER.md. Execute command-kind validations with agent-work run-check --criterion ID using the exact standard Task command in the template from the repository root; no directory overrides or native-command substitutes. Builders leave review-kind criteria unchecked and finish to submit clean committed source. Only independent reviewers assess review rubrics with check --criterion ID --result pass|fail|unverified --note TEXT (source/scenario reference and observed result). Store only current outcomes and bindings. Follow WORKER.md completion rules. No activity reports, logs, transcripts or archived result files."
	else
		args+=(--skill "$AGENT_SKILL_ROOT/director/SKILL.md")
		prompt+=" Read $(jq -r .assignmentRef <<<"$context"). First call agent-coordinate init with the approved resource budget. Create tasks with individual acceptance outcomes; standard root Task commands are automatically bound from skill templates and cannot be overridden; use --not-applicable only for optional gates with a legitimate reason, never to waive missing required Task targets or tools. Code-coverage metrics are not completion criteria. Dispatch builders and independent reviewers directly using current source-bound validation state. Accept builder completion before independent review; never copy builder checkboxes into a reviewer. Complete tasks after current required reviews and integration. Use agent-coordinate check --criterion ID for derived state validations, not --result pass; finish revalidates actual delivery. Do not create activity/history reports or summary artifacts, launch another coordinator or expose child topology to the dispatcher."
	fi
	pi "${args[@]}" -- "$prompt" || code=$?
fi
jq -cn --arg run "$(jq -r .runID <<<"$context")" --argjson code "$code" --arg at "$(agent_now)" '{runID:$run,exitCode:$code,observedAt:$at,source:"launcher observed child exit"}' | agent_atomic "$directory/exit.json"
if [[ "$AGENT_ROLE" == skill ]]; then agent_notify "$(jq -r .parentDir <<<"$context")"; else agent_notify "$(jq -r .runtimeDir <<<"$context")"; fi
exit "$code"
