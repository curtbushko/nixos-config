#!/usr/bin/env bash
set -euo pipefail
for tool in nix-build bash mkdir mv ln grep cmp dirname; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-packaging.XXXXXX")"
trap 'mkdir -p "$repo/.trash/agent-packaging-tests"; mv "$work" "$repo/.trash/agent-packaging-tests/"' EXIT
mkdir -p "$work/bin"
# Only native packages are built. The separate matrix evaluates foreign platforms.
nix-build --no-out-link "$root/tests/agent-packages.nix" -A agent-work -A agent-coordinate -A agent-dispatch >"$work/packages"
while IFS= read -r package; do
	for command in "$package"/bin/agent-*; do
		name="${command##*/}"
		ln -s "$command" "$work/bin/$name"
		env -i HOME="$work" PATH=/usr/bin:/bin AGENT_CONTRACT_ROOT=/missing AGENT_SKILL_ROOT=/missing "$command" --help >"$work/$name.help"
		grep -F '/agent-contracts/USAGE.md' "$work/$name.help"
	done
done <"$work/packages"
# Assert actual built resource layout/content, not only source mapping strings.
resources="$(awk '/^Guide: / {sub(/\/agent-contracts\/USAGE.md$/, "", $2); print $2}' "$work/agent-work.help")"
[[ -f "$resources/agent-contracts/WORKER.md" && -f "$resources/agent-contracts/workflow-common.template.json" ]]
[[ -f "$resources/skills/nix-test-reviewer/workflow.template.json" ]]
cmp "$resources/agent-contracts/current.sh" "$root/agent-contracts/current.sh"
cmp "$resources/agent-contracts/validation.sh" "$root/agent-contracts/validation.sh"
AGENT_TEST_COMMAND_DIR="$work/bin" bash "$root/tests/agent-current_test.sh"
printf 'Native packaged public interfaces and shared resources passed; no activation performed.\n'
