#!/usr/bin/env bash
set -euo pipefail
for tool in dirname find grep jq yq sha256sum; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo="$(cd "$root/../../.." && pwd)"
for name in agent-work agent-coordinate agent-dispatch; do
	[[ ! -e "$repo/modules/home/scripts/$name" ]] || {
		printf 'Retired launcher remains: %s\n' "$name" >&2
		exit 1
	}
done
for name in current.sh validation.sh execute.sh notifications.mjs no-history-tools.mjs no-history-tools.ts states.json workflow-common.template.yaml; do
	[[ ! -e "$root/agent-contracts/$name" ]] || {
		printf 'Retired runtime resource remains: %s\n' "$name" >&2
		exit 1
	}
done
# Historical decision records and pinned templates are evidence, not active guidance.
while IFS= read -r -d '' file; do
	if grep -nE 'agent-(work|coordinate|dispatch)|run-check|check --result|block --note|AGENT_CONTEXT_FILE' "$file"; then
		printf 'Retired protocol in active guidance: %s\n' "$file" >&2
		exit 1
	fi
done < <(find "$root/skills" -type f -name '*.md' ! -name decisions.md -print0)
for file in WORKER.md REVIEWING.md communication.md; do
	if grep -nE 'agent-(work|coordinate|dispatch)|run-check|check --result|block --note' "$root/agent-contracts/$file"; then
		printf 'Retired protocol in shared contract: %s\n' "$file" >&2
		exit 1
	fi
done
for file in "$root"/skills/*/*.template.yaml; do
	[[ "$file" != *.v[0-9]*.template.yaml ]] || continue
	yq -o=json '.' "$file" | jq -e 'has("id")|not' >/dev/null && continue
	# Discovery/rubric metadata is descriptive; no retired launcher/envelope remains.
	yq -o=json '.' "$file" | jq -e '[keys[] | select(IN("common","finish","command"))] | length==0' >/dev/null || {
		printf 'Retired launcher/envelope metadata: %s\n' "$file" >&2
		exit 1
	}
done
# Removing ignored compatibility headers must not change any pinned engine payload.
while IFS=' ' read -r expected file; do
	file="${file# }"
	actual="$(yq -o=json '.' "$root/$file" | jq -S -c 'del(.skill,.mode,.activity,.specialty,.canonical,.common,.criteria,.finish,.command)' | sha256sum)"
	[[ "${actual%% *}" == "$expected" ]] || {
		printf 'Pinned template payload changed: %s\n' "$file" >&2
		exit 1
	}
done <"$root/tests/workflow-template-digests.sha256"
(cd "$root" && sha256sum --check tests/workflow-history-digests.sha256)
printf 'Workflow-only orchestration and unchanged pinned template payloads passed.\n'
