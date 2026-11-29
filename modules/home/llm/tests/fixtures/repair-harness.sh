#!/usr/bin/env bash
# Sourced by deterministic tests; all actors and state are disposable.
set -euo pipefail
unset AGENT_ROLE AGENT_CONTEXT_FILE AGENT_PACKAGED AGENT_BIN_DIR AGENT_SKILL_ROOT
for tool in bash git jq mktemp mkdir mv dirname sleep sha256sum; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
scripts="$repo/modules/home/scripts"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-repair.XXXXXX")"
cleanup() {
	local ready
	for ready in "$work"/state-*/coordination/coordinator/work/*/scratch/ready; do
		[[ ! -f "$ready" ]] || printf 'stop\n' >"${ready%ready}stop"
	done
	mkdir -p "$repo/.trash/agent-repair-tests"
	mv "$work" "$repo/.trash/agent-repair-tests/"
}
trap cleanup EXIT
export AGENT_CONTRACT_ROOT="$root/agent-contracts" AGENT_SKILL_ROOT="$root/skills" AGENT_BIN_DIR="$scripts"
reject() {
	if "$@" >"$work/rejected.log" 2>&1; then
		printf 'Unexpected success: %s\n' "$*" >&2
		exit 1
	fi
}
dispatch() { bash "$scripts/agent-dispatch" --repo "$subject" "$@"; }
coordinate() { AGENT_ROLE=coordinator bash "$scripts/agent-coordinate" --context "$owner/context.json" "$@"; }
worker() { AGENT_ROLE=skill AGENT_CONTEXT_FILE="$owner/work/${actor:?fixture actor required}/context.json" bash "$scripts/agent-work" "$@"; }
setup() {
	local name="$1"
	subject="$work/repo-$name"
	export AGENT_STATE_ROOT="$work/state-$name"
	owner="$AGENT_STATE_ROOT/coordination/coordinator"
	export state="$owner/state.json"
	mkdir -p "$subject"
	git init -q -b main "$subject"
	git -C "$subject" config user.name Fixture
	git -C "$subject" config user.email fixture@example.invalid
	printf 'Approved synthetic repair test\n' >"$subject/plan.md"
	git -C "$subject" add plan.md
	git -C "$subject" commit -qm 'Fixture'
	dispatch init --run coordinator --assignment-file "$subject/plan.md" >/dev/null
	coordinate init --builders 2 --reviewers 1 --gates 1 --cpu 2 --memory 2 >/dev/null
}
wait_ready() {
	local attempt
	for ((attempt = 0; attempt < 100; attempt++)); do
		[[ ! -f "$owner/work/$actor/scratch/ready" ]] || return 0
		sleep 0.1
	done
	printf 'Fixture never became ready: %s\n' "$actor" >&2
	exit 1
}
spawn() { coordinate dispatch --task "$1" --run "$2" --provider process --runner "$root/tests/fixtures/agent-repair-worker" >/dev/null; }
collect_accept() {
	local run="$1" attempt
	for ((attempt = 0; attempt < 20; attempt++)); do
		coordinate collect --wait 1s >/dev/null
		[[ ! -f "$owner/work/$run/exit.json" ]] || break
	done
	jq -e '.exitCode==0' "$owner/work/$run/exit.json" >/dev/null
	coordinate accept --run "$run" >/dev/null
}
finish_idle() {
	worker result artifact --artifact-file "$subject/plan.md" >/dev/null
	reject worker finish --wait 0s
	coordinate collect --wait 0s >/dev/null
	worker finish --wait 0s >/dev/null
	printf 'stop\n' >"$owner/work/$actor/scratch/stop"
	collect_accept "$actor"
}
