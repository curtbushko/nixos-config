#!/usr/bin/env bash
set -euo pipefail
for tool in nix-build nix-store bash mkdir mv grep cmp dirname env jq; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/workflow-packaging.XXXXXX")"
trap 'mkdir -p "$repo/.trash/agent-packaging-tests"; mv "$work" "$repo/.trash/agent-packaging-tests/"' EXIT
# Build the native executable and its actual provider-shared resources only.
package="$(nix-build --no-out-link "$root/tests/agent-packages.nix" -A workflow)"
resources="$(nix-build --no-out-link "$root/tests/agent-packages.nix" -A workflow.resources)"
engine="$package/bin/workflow"
[[ -x "$engine" ]]
env -i HOME="$work" PATH=/nonexistent WORKFLOW_SKILL_ROOT=/missing "$engine" --store "$work/state" template bootstrap >"$work/bootstrap.json"
env -i HOME="$work" PATH=/nonexistent "$engine" --store "$work/state" template list >"$work/templates.json"
for id in runtime-dispatch@1 director@1 story-delivery@1 subtask-delivery@1 story-acceptance@1 go-developer@1 node-developer@1 zig-developer@1; do
	jq -e --arg id "$id" 'index($id) != null' "$work/templates.json" >/dev/null
done
nix-store --query --requisites "$package" >"$work/closure"
for dependency in yq-go git go-task bash openssh; do
	grep -E "/[^/]+-$dependency-[^/]+$" "$work/closure" >/dev/null
done
if grep -E '/[^/]+-agent-(work|coordinate|dispatch)(-|$)' "$work/closure"; then
	printf 'Retired command package in workflow closure\n' >&2
	exit 1
fi
for name in current.sh validation.sh execute.sh notifications.mjs no-history-tools.mjs no-history-tools.ts states.json workflow-common.template.yaml; do
	[[ ! -e "$resources/agent-contracts/$name" ]]
done
for file in ENGINE.md WORKER.md REVIEWING.md USAGE.md communication.md; do
	cmp "$resources/agent-contracts/$file" "$root/agent-contracts/$file"
done
for skill in go-builder node-builder zig-builder go-reviewer go-code-review node-reviewer zig-reviewer zig-code-review architecture-reviewer; do
	[[ ! -e "$resources/skills/$skill" ]]
	jq -e --arg skill "$skill" 'has($skill) | not' "$resources/agent-contracts/skills.json" >/dev/null
done
for language in go node zig; do
	cmp "$resources/skills/$language-architecture-reviewer/SKILL.md" "$root/skills/$language-architecture-reviewer/SKILL.md"
	version=1
	[[ "$language" != zig ]] || version=2
	jq -e --arg id "$language-architecture-reviewer@$version" 'index($id) != null' "$work/templates.json" >/dev/null
done
[[ -f "$resources/skills/nix-test-reviewer/nix-test-reviewer.template.yaml" ]]
[[ -f "$resources/skills/director/SKILL.md" && ! -d "$resources/workflows" ]]
for language in go node zig; do
	cmp "$resources/skills/$language-team/SKILL.md" "$root/skills/$language-team/SKILL.md"
	cmp "$resources/skills/$language-team/references/orchestration.md" "$root/skills/$language-team/references/orchestration.md"
done
printf 'Native workflow interface, clean closure and shared provider resources passed; no activation.\n'
