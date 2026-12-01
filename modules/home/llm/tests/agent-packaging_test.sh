#!/usr/bin/env bash
set -euo pipefail
for tool in nix-build nix-store bash mkdir mv ln grep cmp dirname awk env jq; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-packaging.XXXXXX")"
trap 'mkdir -p "$repo/.trash/agent-packaging-tests"; mv "$work" "$repo/.trash/agent-packaging-tests/"' EXIT
mkdir -p "$work/bin"
# Only native packages are built. The separate matrix evaluates foreign platforms.
nix-build --no-out-link "$root/tests/agent-packages.nix" -A agent-work -A agent-coordinate -A agent-dispatch -A workflow >"$work/packages"
engine=''
while IFS= read -r package; do
	if [[ -x "$package/bin/workflow" ]]; then
		engine="$package/bin/workflow"
		env -i HOME="$work" PATH=/nonexistent WORKFLOW_SKILL_ROOT=/missing "$engine" --store "$work/workflow-state" template bootstrap >"$work/workflow-bootstrap.json"
		env -i HOME="$work" PATH=/nonexistent "$engine" --store "$work/workflow-state" template list >"$work/workflow-templates.json"
		nix-store --query --requisites "$package" >"$work/workflow-closure"
		for dependency in yq-go git go-task bash openssh; do
			grep -E "/[^/]+-$dependency-[^/]+$" "$work/workflow-closure" >/dev/null
		done
		for id in runtime-dispatch@1 director@1 story-delivery@1 subtask-delivery@1 story-acceptance@1 go-builder@1 zig-builder@1; do
			jq -e --arg id "$id" 'index($id) != null' "$work/workflow-templates.json" >/dev/null
		done
		continue
	fi
	for command in "$package"/bin/agent-*; do
		name="${command##*/}"
		ln -s "$command" "$work/bin/$name"
		env -i HOME="$work" PATH=/usr/bin:/bin AGENT_CONTRACT_ROOT=/missing AGENT_SKILL_ROOT=/missing "$command" --help >"$work/$name.help"
		grep -F '/agent-contracts/USAGE.md' "$work/$name.help"
	done
done <"$work/packages"
[[ -n "$engine" ]]
# Assert actual built resource layout/content, not only source mapping strings.
resources="$(awk '/^Guide: / {sub(/\/agent-contracts\/USAGE.md$/, "", $2); print $2}' "$work/agent-work.help")"
[[ -f "$resources/agent-contracts/WORKER.md" && -f "$resources/agent-contracts/workflow-common.template.yaml" ]]
[[ -f "$resources/skills/nix-test-reviewer/nix-test-reviewer.template.yaml" ]]
[[ -f "$resources/skills/director/SKILL.md" && ! -d "$resources/workflows" ]]
cmp "$resources/agent-contracts/current.sh" "$root/agent-contracts/current.sh"
cmp "$resources/agent-contracts/validation.sh" "$root/agent-contracts/validation.sh"
AGENT_TEST_COMMAND_DIR="$work/bin" bash "$root/tests/agent-current_test.sh"
printf 'Native packaged public interfaces and shared resources passed; no activation performed.\n'
