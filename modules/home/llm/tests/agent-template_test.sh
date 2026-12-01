#!/usr/bin/env bash
set -euo pipefail
for tool in bash dirname mktemp mkdir mv yq jq find; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-template.XXXXXX")"
trap 'mkdir -p "$repo/.trash/agent-template-tests"; mv "$work" "$repo/.trash/agent-template-tests/"' EXIT
export AGENT_CONTRACT_ROOT="$root/agent-contracts" AGENT_SKILL_ROOT="$root/skills"
# shellcheck source-path=SCRIPTDIR
# shellcheck source=../agent-contracts/current.sh
source "$AGENT_CONTRACT_ROOT/current.sh"
reject_template() {
	if (agent_template "$1") >/dev/null 2>&1; then
		printf 'Unexpected template acceptance: %s\n' "$1" >&2
		exit 1
	fi
}
# Real YAML features and scalar types must survive normalization to JSON.
printf '%s\n' 'name: "quoted: value"' 'enabled: false' 'absent: null' 'items: [one, two]' 'description: |-' '  first line' '  second line' >"$work/valid.yaml"
agent_template "$work/valid.yaml" | jq -e '.name=="quoted: value" and .enabled==false and .absent==null and .items==["one","two"] and .description=="first line\nsecond line"' >/dev/null
for value in '' 'name: [' '[one, two]' 'null' $'name: first\n---\nname: second'; do
	printf '%s\n' "$value" >"$work/invalid.yaml"
	reject_template "$work/invalid.yaml"
done
reject_template "$work/missing.yaml"
[[ -f "$AGENT_SKILL_ROOT/go-developer/go-developer.template.yaml" ]]
agent_criteria go-developer | jq -e '.build.validation.command=="task build" and .lint.validation.command=="task lint"' >/dev/null
[[ -z "$(find "$root/skills" "$root/agent-contracts" -name '*.template.json' -print)" ]]
while IFS= read -r file; do
	agent_template "$file" >/dev/null
done < <(find "$root/skills" "$root/agent-contracts" -name '*.template.yaml' -type f)
printf 'Named YAML templates passed: typed scalars, multiline text, real criteria and malformed/multi-document rejection.\n'
