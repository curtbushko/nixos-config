#!/usr/bin/env bash
set -euo pipefail
for tool in bash dirname grep jq; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
# The language entry routes to one coordinator; direct skills keep their own checks.
grep -F 'delivery-coordinator' "$root/skills/zig-team/SKILL.md" >/dev/null
jq -e '.mode=="entrypoint" and .canonical=="delivery-coordinator"' "$root/skills/zig-team/workflow.template.json" >/dev/null
for skill in zig-developer zig-code-reviewer zig-test-reviewer; do
	jq -e '.mode=="dispatchable" and (.criteria|type=="object" and length>0)' "$root/skills/$skill/workflow.template.json" >/dev/null
done
bash "$root/tests/agent-skill-contracts_test.sh"
printf 'Zig role policy passed: coordinator entry and independent skill checklists.\n'
