#!/usr/bin/env bash
set -euo pipefail

command -v jq >/dev/null
role=$(jq -r '.execution.role' "$WORKFLOW_ASSIGNMENT")
controlling=false
actor_parent=0
if [[ -f "/proc/$PPID/stat" ]]; then
	read -r _ _ _ actor_parent _ <"/proc/$PPID/stat"
fi
if [[ -f "/proc/$$/stat" ]]; then
	read -r _ _ _ _ group session tty foreground _ <"/proc/$$/stat"
	if [[ "$session" == "$PPID" && "$foreground" == "$group" && "$tty" != 0 ]]; then
		controlling=true
	fi
fi
jq -n --argjson controlling "$controlling" --arg role "$role" \
	--arg session "${REX_SESSION:-}" --arg block "${REX_BLOCK:-}" \
	--arg cwd "$PWD" --argjson pid "$BASHPID" --argjson parent "$actor_parent" \
	'{role:$role,session:$session,block:$block,cwd:$cwd,pid:$pid,controlling:$controlling,actorParentPID:$parent}' \
	>"$REX_TEST_OBSERVATIONS/$WORKFLOW_EXECUTION_ID.json"
"$WORKFLOW_BIN" assignment >/dev/null
if [[ -n "${REX_TEST_LIVE_DELAY:-}" ]]; then sleep "$REX_TEST_LIVE_DELAY"; fi
if [[ "$role" == director ]]; then
	jq -n --argjson bindings "$REX_TEST_BINDINGS" \
		'{state:"completed",outcome:"pass",outputs:{bindings:$bindings}}' >"$WORKFLOW_RESULT"
else
	if [[ "${REX_TEST_SLOW:-}" == 1 ]]; then
		sleep 20
		touch "$REX_TEST_OBSERVATIONS/late-writer"
	fi
	if [[ "${REX_TEST_DETACH:-}" == 1 ]]; then
		sleep 20 &
	fi
	if [[ "$role" == reviewer && "${REX_TEST_MUTATE_REVIEW:-}" == 1 ]]; then
		printf 'changed\n' >reviewer-change
		git add reviewer-change
		git commit -qm 'Fixture review mutation'
	fi
	printf '%s\n' '{"state":"completed","outcome":"pass","evidence":["fixture assessment"]}' >"$WORKFLOW_RESULT"
	if [[ -n "${REX_TEST_EXIT_AFTER_PASS:-}" ]]; then
		exit "$REX_TEST_EXIT_AFTER_PASS"
	fi
fi
