#!/usr/bin/env bash
set -euo pipefail
for tool in bash dirname grep jq yq; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
# The language entry routes to one coordinator; direct skills keep their own checks.
grep -F 'director' "$root/skills/zig-team/SKILL.md" >/dev/null
yq -o=json '.' "$root/skills/zig-team/zig-team.template.yaml" | jq -e '.mode=="entrypoint" and .canonical=="director"' >/dev/null
for skill in zig-developer zig-code-reviewer zig-test-reviewer; do
	yq -o=json '.' "$root/skills/$skill/$skill.template.yaml" | jq -e '.mode=="dispatchable" and (.criteria|type=="object" and length>0)' >/dev/null
done
bash "$root/tests/agent-skill-contracts_test.sh"
printf 'Zig role policy passed: coordinator entry and independent skill checklists.\n'
