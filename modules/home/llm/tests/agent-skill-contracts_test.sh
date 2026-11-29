#!/usr/bin/env bash
set -euo pipefail
for tool in jq dirname find sort; do command -v "$tool" >/dev/null || exit 1; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# Removed skills must not remain discoverable or be shipped as retired stubs.
jq -e 'all(.[];.mode!="retired")' "$root/agent-contracts/skills.json" >/dev/null
count=0
while IFS= read -r skill; do
	file="$root/skills/$skill/workflow.template.json"
	jq -e --arg skill "$skill" --slurpfile catalog "$root/agent-contracts/skills.json" '
	  .skill==$skill and .mode==$catalog[0][$skill].mode and
	  (if .mode=="dispatchable" then
	    (.criteria|type=="object" and length>0 and all(to_entries[];(.key|test("^[a-zA-Z0-9._-]+$")) and (.value|type=="object" and (.description|type=="string" and length>0) and (.validation.kind|IN("command","review","state")) and (if .validation.kind=="command" then (.validation.optional|type=="boolean") and (.validation.command|type=="string" and test("^task [a-z][a-z0-9:_-]*$")) elif .validation.kind=="review" then (.validation.method|type=="string" and length>0) and (.validation.passWhen|type=="string" and length>0) else true end)))) and
	    .common=="../../agent-contracts/workflow-common.template.json" and
	    (.activity!="reviewing" or .reviewKey==$catalog[0][$skill].reviewKey)
	  else .canonical==$catalog[0][$skill].canonical end) and
	  ([..|objects|keys[]|select(.=="schemaVersion" or .=="templateVersion" or .=="resultFields")]|length==0)
	' "$file" >/dev/null
	count=$((count + 1))
done < <(jq -r 'keys[]' "$root/agent-contracts/skills.json")
[[ "$count" == "$(jq 'length' "$root/agent-contracts/skills.json")" ]]
# Discovery and the catalog must agree; no obsolete directory may be deployed.
[[ "$(find "$root/skills" -mindepth 1 -maxdepth 1 -type d -exec basename {} \; | sort)" == "$(jq -r 'keys[]' "$root/agent-contracts/skills.json" | sort)" ]]
# Distinct language code/test roles remain independently customizable.
for language in bash nix node go zig; do
	jq -e --arg language "$language" '[to_entries[]|select(.value.reviewKey==($language+":code") or .value.reviewKey==($language+":test"))]|length==2' "$root/agent-contracts/skills.json" >/dev/null
done
# Minimum criterion IDs mirror the named skill procedures and their required guidance.
# Keep build, formatting, lint and test duties separate; reviewers own different checks.
while IFS='|' read -r skill minimum; do
	jq -e --argjson minimum "$(printf '%s' "$minimum" | jq -R 'split(" ")')" '
	  .criteria as $criteria | all($minimum[]; $criteria[.] | .description|type=="string" and length>0)
	' "$root/skills/$skill/workflow.template.json" >/dev/null || {
		printf 'Missing individual skill requirements: %s\n' "$skill" >&2
		exit 1
	}
done <<'CRITERIA'
architecture-reviewer|revision constraints interfaces migration lifetime recovery documentation focused-checks
bash-code-reviewer|revision requirements quoting status stdin cleanup portability shellcheck shfmt focused-checks documentation
bash-test-reviewer|revision requirements regressions failure-paths fixtures assertions focused-tests
code-architect|current-state alternatives contracts migration operations task-criteria readiness authority
delivery-coordinator|requirements ownership dependencies resources builders reviews fixes integration boundaries
go-code-reviewer|revision requirements callers errors cancellation concurrency lifetime compatibility lint focused-checks documentation
go-developer|assignment requirements regressions formatting lint unit-tests build integration errors cancellation lifetime self-review candidate scope
go-test-reviewer|revision requirements regressions assertions failure-paths isolation integration focused-tests
godot|requirements regressions editor-runtime script-errors unit-tests type-hints null-safety signals node-cache configuration resources components scene-boundaries profiling text-output
godot-csharp|requirements regressions build editor-runtime unit-tests bdd nullable signals async node-cache configuration resources components solid text-output
grill-me|branches code-exploration one-question recommendations dependencies assumptions agreement
humanize|meaning voice patterns specificity rhythm final-audit
minecraft-mods|modpack-directory packwiz dependencies index side versions server-package hashes
nix-code-reviewer|revision requirements options platforms inputs impurity interpolation closure evaluation formatting focused-checks documentation
nix-test-reviewer|revision requirements regressions evaluation build runtime option-cases platforms fallbacks focused-tests
node-code-reviewer|revision requirements promises errors cleanup cancellation concurrency modules inputs compatibility lint focused-checks documentation
node-developer|assignment requirements regressions formatting lint unit-tests build integration promises lifetime inputs sensitive-output candidate scope
node-test-reviewer|revision requirements regressions assertions async isolation cleanup concurrency integration focused-tests
prd|problem evidence personas requirement-ids acceptance metrics non-goals dependencies approval introduction clarity
product-manager|requirements audience usability-brief priorities specialists decisions outcomes limitations
repo-maintainer|scope reproducibility renovate advisories compatibility regressions build lint formatting shellcheck shfmt unit-tests evaluation artifacts candidate preservation
repo-maintenance-reviewer|revision configuration renovate advisories compatibility reproducibility evaluation build artifacts safe-checks preservation
rfc|overview background requirements alternatives contracts data security usability rollout rollback testing authority
security-analyst|trust inputs risks constraints negative-tests safe-validation authority limitations
security-reviewer|revision trust inputs authorization sensitive-data exhaustion constraints negative-tests adversarial limits
skill-creation|role trigger boundaries word-budget references contracts baseline behavioral-evaluation limitations deployment
to-phases|approval milestones requirements dependencies interfaces ownership task-criteria tdd deferred output
to-prd|context requirements acceptance non-goals evidence contradictions dependencies approval preservation output
usability-designer|audience journeys errors automation accessibility conventions task-criteria authority
usability-reviewer|revision completion first-use errors contracts accessibility documentation evidence
write-phase|approval phase-scope acceptance files verification dependencies parallelism preservation output
zig-code-reviewer|revision requirements allocators errors cleanup concurrency lifecycle dead-code style formatting compilation documentation
zig-comment-reviewer|intent contracts constraints lifetime security compatibility clarity references
zig-developer|assignment requirements regressions formatting lint unit-tests leaks build integration allocators errors cleanup resources candidate scope
zig-test-reviewer|revision requirements regressions assertions failure-paths ownership leaks isolation integration focused-tests protection
CRITERIA
for file in "$root"/skills/*/workflow.template.json; do
	jq -e '.mode!="dispatchable" or (.criteria | has("validation") or has("role-checks") | not)' "$file" >/dev/null
done
# All languages and reviewers share the same root Task command for each gate.
while IFS='|' read -r criterion command; do
	for file in "$root"/skills/*/workflow.template.json; do
		jq -e --arg id "$criterion" --arg command "$command" '.criteria[$id].validation as $v|$v.kind!="command" or $v.command==$command' "$file" >/dev/null
	done
done <<'COMMANDS'
build|task build
compilation|task build
lint|task lint
shellcheck|task lint
formatting|task fmt-check
shfmt|task fmt-check
unit-tests|task test
focused-tests|task test
integration|task test:integration
bdd|task test:bdd
editor-runtime|task test:runtime
runtime|task test:runtime
evaluation|task check
safe-checks|task check
artifacts|task test:artifacts
word-budget|task lint
references|task lint
contracts|task lint
COMMANDS
# Code-coverage metrics are not completion criteria.
for file in "$root"/skills/*/workflow.template.json; do
	jq -e '(.criteria//{})|has("coverage")|not' "$file" >/dev/null
done
# Executable gates cannot silently become worker-assessed prose again.
for skill in go-developer node-developer zig-developer; do
	jq -e '[.criteria.build,.criteria.lint,.criteria.formatting,.criteria["unit-tests"]]|all(.[];.validation.kind=="command")' "$root/skills/$skill/workflow.template.json" >/dev/null
done
jq -e '.criteria.shellcheck.validation.kind=="command" and .criteria.shfmt.validation.kind=="command"' "$root/skills/repo-maintainer/workflow.template.json" >/dev/null
jq -e 'all(.criteria[];.validation.kind=="state")' "$root/skills/delivery-coordinator/workflow.template.json" >/dev/null
printf 'Skill validation contracts passed: %s active declarations, executable gates and independent review rubrics.\n' "$count"
