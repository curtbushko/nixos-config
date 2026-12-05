#!/usr/bin/env bash
set -euo pipefail
for tool in dirname find yq jq; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# Parsing/rejection behavior belongs to workflow.LoadDocument/LoadTemplate and the
# Go TestYAMLContractsAndSingleDocument suite, not another shell runtime reader.
while IFS= read -r -d '' file; do
	yq -o=json '.' "$file" | jq -s -e 'length==1 and (.[0]|type=="object")' >/dev/null
done < <(find "$root/skills" "$root/agent-contracts" -name '*.template.yaml' -type f -print0)
[[ -z "$(find "$root/skills" "$root/agent-contracts" -name '*.template.json' -print)" ]]
printf 'Named YAML authoring documents are single objects; engine parser guards run in Go.\n'
