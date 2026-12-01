#!/usr/bin/env bash
# Real public commands, synthetic roles: validation cannot be self-certified.
set -euo pipefail
unset AGENT_ROLE AGENT_CONTEXT_FILE AGENT_PACKAGED AGENT_BIN_DIR AGENT_RUN_ID
for tool in bash git jq mktemp mkdir mv cp dirname sleep find grep task yq; do command -v "$tool" >/dev/null || exit 1; done
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-validation.XXXXXX")"
cleanup() {
	for run in builder reviewer replacement missing; do touch "$work/stop-$run"; done
	sleep 0.2
	mkdir -p "$repo/.trash/agent-validation-tests"
	mv "$work" "$repo/.trash/agent-validation-tests/"
}
trap cleanup EXIT
trap 'printf "Validation assertion failed at line %s\n" "$LINENO" >&2' ERR
export AGENT_CONTRACT_ROOT="$repo/modules/home/llm/agent-contracts" AGENT_SKILL_ROOT="$work/skills" AGENT_STATE_ROOT="$work/state" TEST_VALIDATION_WORK="$work"
scripts="$repo/modules/home/scripts"
cp -R "$repo/modules/home/llm/skills" "$AGENT_SKILL_ROOT"
# Tiny project-specific fixtures keep tests focused on enforcement, not prose.
yq -o=json '.' "$AGENT_SKILL_ROOT/product-manager/product-manager.template.yaml" | jq '.criteria={requirements:{description:"Required artifact is correct",validation:{kind:"review",method:"Inspect plan.md against the approved brief",passWhen:"No accepted requirement is missing"}},build:{description:"Project builds",validation:{kind:"command",optional:false,command:"task build"}},lint:{description:"Project lint passes",validation:{kind:"command",optional:true,command:"task lint"}}}' | yq -P -p=json -o=yaml '.' >"$work/template"
mv "$work/template" "$AGENT_SKILL_ROOT/product-manager/product-manager.template.yaml"
yq -o=json '.' "$AGENT_SKILL_ROOT/bash-code-reviewer/bash-code-reviewer.template.yaml" | jq '.criteria={requirements:{description:"Artifact meets the brief",validation:{kind:"review",method:"Compare artifact and brief independently",passWhen:"All accepted requirements are present"}}}' | yq -P -p=json -o=yaml '.' >"$work/template"
mv "$work/template" "$AGENT_SKILL_ROOT/bash-code-reviewer/bash-code-reviewer.template.yaml"
subject="$work/repo"
mkdir -p "$subject"
git init -q -b main "$subject"
git -C "$subject" config user.name Fixture
git -C "$subject" config user.email fixture@example.invalid
printf 'Approved artifact\n' >"$subject/plan.md"
cat >"$subject/check-build" <<'CHECK'
#!/usr/bin/env bash
set -euo pipefail
if [[ -f "$TEST_VALIDATION_WORK/mutate-source" ]]; then printf 'Mutation\n' >>plan.md; exit 0; fi
if [[ -f "$TEST_VALIDATION_WORK/missing-tool" ]]; then __agent_validation_missing_tool__; fi
if [[ -f "$TEST_VALIDATION_WORK/read-stdin" ]]; then read -r input; fi
test "$PWD" = "$(git rev-parse --show-toplevel)"
test -f Taskfile.yml
test "$(<plan.md)" = "Approved artifact"
printf DO_NOT_RETAIN_COMMAND_OUTPUT
[[ ! -f "$TEST_VALIDATION_WORK/fail-build" ]]
CHECK
cat >"$subject/Taskfile.yml" <<'TASKS'
version: '3'
tasks:
  build:
    cmds:
      - bash check-build
TASKS
git -C "$subject" add .
git -C "$subject" commit -qm 'Validation fixture'
cat >"$work/runner" <<'RUNNER'
#!/usr/bin/env bash
set -euo pipefail
agent-work start >/dev/null
while [[ ! -f "$TEST_VALIDATION_WORK/stop-$AGENT_RUN_ID" ]]; do sleep 0.05; done
RUNNER
dispatch() { bash "$scripts/agent-dispatch" --repo "$subject" "$@"; }
context="$(dispatch init --run validation --assignment-file "$subject/plan.md" | jq -er .contextFile)"
coordinate() { AGENT_ROLE=coordinator bash "$scripts/agent-coordinate" --context "$context" "$@"; }
worker() { AGENT_ROLE=skill bash "$scripts/agent-work" --context "$worker_context" "$@"; }
reject() { if "$@" >/dev/null 2>&1; then
	printf 'Unexpected acceptance: %s\n' "$*" >&2
	exit 1
fi; }
wait_started() {
	for ((n = 0; n < 100; n++)); do
		[[ "$(worker status | jq -r .workflow.state)" != in-progress ]] || return 0
		sleep 0.05
	done
	return 1
}
stop_role() {
	touch "$work/stop-$1"
	for ((n = 0; n < 100; n++)); do
		coordinate inspect --run "$1" | jq -e '.processState=="exited" and .exitCode==0' >/dev/null && return
		sleep 0.05
	done
	return 1
}
capacity() {
	reject worker capacity request --wait 0s
	coordinate collect --wait 0s >/dev/null
	worker capacity request --wait 0s >/dev/null
}
coordinate init --builders 1 --reviewers 1 --gates 1 >/dev/null
reject coordinate task add --task no-review --skill product-manager --approval-file "$subject/plan.md" --owned-path .
reject coordinate task add --task unknown --skill product-manager --approval-file "$subject/plan.md" --require-review bash:code --validation product-manager.invented=true
reject coordinate task add --task bypass --skill product-manager --approval-file "$subject/plan.md" --require-review bash:code --not-applicable product-manager.build='No tool installed'
reject coordinate task add --task blank --skill product-manager --approval-file "$subject/plan.md" --require-review bash:code --not-applicable 'product-manager.lint=   '
for substitute in 'bash check-build' 'task -d subdir build' 'task build; true'; do
	reject coordinate task add --task substitution --skill product-manager --approval-file "$subject/plan.md" --require-review bash:code --validation "product-manager.build=$substitute"
done
coordinate task add --task missing --skill product-manager --approval-file "$subject/plan.md" --owned-path . --require-review bash:code | jq -e '.validations["product-manager.build"]=="task build"' >/dev/null
coordinate task add --task unit --skill product-manager --approval-file "$subject/plan.md" --owned-path . --require-review bash:code \
	--not-applicable 'product-manager.lint=This fixture has no configured lint gate' \
	--acceptance 'artifact=plan.md contains the approved artifact' >/dev/null
coordinate dispatch --task unit --run builder --runner "$work/runner" >/dev/null
worker_context="$(coordinate inspect --run builder | jq -er .contextFile)"
wait_started
reject worker check --criterion build --result pass
reject worker check --criterion requirements --result pass --note 'I wrote it'
reject worker finish
capacity
reject worker run-check --criterion build --command true
reject worker run-check --criterion build --command 'task -d nested build'
reject worker run-check --criterion build --command 'task build; true'
worker run-check --criterion build >/dev/null
worker run-check --criterion lint >/dev/null
worker status | jq -e '.workflow.criteria.build==true and .workflow.criteria.lint=="not-applicable" and .workflow.criteria.requirements==null and .validation.build.source!=null and .validation.lint.reason!=""' >/dev/null
# Failed checks cannot be manually promoted, and only current outcomes survive.
touch "$work/fail-build"
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==false' >/dev/null
reject worker check --criterion build --result pass
reject worker finish
mv "$work/fail-build" "$work/disabled-build-failure"
touch "$work/missing-tool"
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==false and .validation.build.exitCode!=0' >/dev/null
mv "$work/missing-tool" "$work/disabled-missing-tool"
# stdin is isolated: this fails promptly rather than consuming a worker input.
touch "$work/read-stdin"
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==false' >/dev/null
mv "$work/read-stdin" "$work/disabled-stdin-check"
source="$(worker paths | jq -er .workspace)"
# Do not climb to a parent Taskfile or fall back to a native script.
cat >"$work/Taskfile.yml" <<'PARENT'
version: '3'
tasks:
  build:
    cmds:
      - touch "$TEST_VALIDATION_WORK/escaped-root"
PARENT
mv "$source/Taskfile.yml" "$work/root-taskfile"
git -C "$source" add -u
git -C "$source" commit -qm 'Fixture without root Taskfile'
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==false and .validation.build.exitCode==2' >/dev/null
[[ ! -f "$work/escaped-root" ]]
cat >"$source/Taskfile.yml" <<'MISSING'
version: '3'
tasks:
  other:
    cmds:
      - echo not-a-build
MISSING
git -C "$source" add Taskfile.yml
git -C "$source" commit -qm 'Fixture without build target'
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==false and .validation.build.exitCode!=0' >/dev/null
mv "$source/Taskfile.yml" "$work/disabled-taskfile"
mv "$work/root-taskfile" "$source/Taskfile.yml"
git -C "$source" add Taskfile.yml
git -C "$source" commit -qm 'Restore fixture Task targets'
touch "$work/mutate-source"
worker run-check --criterion build >/dev/null
worker status | jq -e '.workflow.criteria.build==null' >/dev/null
reject worker finish
printf 'Approved artifact\n' >"$source/plan.md"
mv "$work/mutate-source" "$work/disabled-source-mutation"
worker run-check --criterion build >/dev/null
printf 'Changed source\n' >"$source/new.txt"
worker status | jq -e '.workflow.criteria.build==null' >/dev/null
reject worker finish
git -C "$source" add new.txt
git -C "$source" commit -qm 'Changed validation source'
reject worker finish
worker run-check --criterion build >/dev/null
worker run-check --criterion lint >/dev/null
worker finish >/dev/null
stop_role builder
coordinate accept --run builder >/dev/null
reject coordinate integrate --task unit
coordinate dispatch --task unit --skill bash-code-reviewer --run reviewer --runner "$work/runner" >/dev/null
worker_context="$(coordinate inspect --run reviewer | jq -er .contextFile)"
wait_started
worker criteria | jq -e 'has("acceptance.skill.requirements") and has("acceptance.task.artifact")' >/dev/null
worker status | jq -e 'all(.workflow.criteria[];.==null)' >/dev/null
reject worker check --criterion requirements --result pass
for id in requirements acceptance.skill.requirements; do worker check --criterion "$id" --result pass --note 'plan.md:1 matches the approved brief' >/dev/null; done
reject worker finish
worker check --criterion acceptance.task.artifact --result fail --note 'Synthetic independent rejection' >/dev/null
worker finish >/dev/null
stop_role reviewer
coordinate accept --run reviewer >/dev/null
reject coordinate integrate --task unit
coordinate dispatch --task unit --skill bash-code-reviewer --run replacement --runner "$work/runner" >/dev/null
worker_context="$(coordinate inspect --run replacement | jq -er .contextFile)"
wait_started
for id in requirements acceptance.skill.requirements acceptance.task.artifact; do worker check --criterion "$id" --result pass --note 'plan.md:1 independently compared with the approved brief' >/dev/null; done
worker finish >/dev/null
stop_role replacement
coordinate accept --run replacement >/dev/null
# A new source cannot inherit either command results or independent assessment.
head="$(git -C "$source" rev-parse HEAD)"
git -C "$source" commit --allow-empty -qm 'Different source identity'
reject coordinate integrate --task unit
git -C "$source" checkout -q --detach "$head"
coordinate integrate --task unit >/dev/null
coordinate task complete --task unit >/dev/null
# Missing unrelated task remains incomplete; the coordinator cannot self-attest it away.
reject coordinate check --criterion integration --result pass
coordinate check --criterion integration >/dev/null
jq -e '.workflow.criteria.integration==false' "$(coordinate paths | jq -er .state)" >/dev/null
[[ -z "$(find "$work/state" -type f \( -name '*.log' -o -name '*.jsonl' \) -print)" ]]
while IFS= read -r file; do
	if grep DO_NOT_RETAIN_COMMAND_OUTPUT "$file" >/dev/null; then exit 1; fi
done < <(find "$work/state" -type f -name '*.json')
printf 'Enforced validation passed: approved commands, source binding, independent rubric/task acceptance and current-only results.\n'
