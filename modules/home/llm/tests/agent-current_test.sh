#!/usr/bin/env bash
# Synthetic actors only; assertions concern current state and template checkboxes.
set -euo pipefail
unset AGENT_ROLE AGENT_CONTEXT_FILE AGENT_PACKAGED AGENT_BIN_DIR AGENT_SKILL_ROOT AGENT_RUN_ID
for tool in bash git jq mktemp mkdir mv dirname sleep find wc cmp grep sha256sum task yq; do command -v "$tool" >/dev/null || exit 1; done
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
work="$(mktemp -d "${TMPDIR:-/tmp}/agent-current.XXXXXX")"
cleanup() {
	printf 'stop\n' >"$work/stop"
	for ((n = 0; n < 50; n++)); do
		[[ ! -f "$work/ready" || -f "$work/stopped" ]] && break
		sleep 0.1
	done
	mkdir -p "$repo/.trash/agent-current-tests"
	mv "$work" "$repo/.trash/agent-current-tests/"
}
trap cleanup EXIT
trap 'printf "Current-state assertion failed at line %s\n" "$LINENO" >&2' ERR
export AGENT_CONTRACT_ROOT="$repo/modules/home/llm/agent-contracts" AGENT_SKILL_ROOT="$repo/modules/home/llm/skills" AGENT_STATE_ROOT="$work/state"
scripts="${AGENT_TEST_COMMAND_DIR:-$repo/modules/home/scripts}"
subject="$work/repo"
mkdir -p "$subject"
git init -q -b main "$subject"
git -C "$subject" config user.name Fixture
git -C "$subject" config user.email fixture@example.invalid
printf 'Approved current-state-only fixture\n' >"$subject/plan.md"
cat >"$subject/Taskfile.yml" <<'TASKS'
version: '3'
tasks:
  lint:
    cmds:
      - git diff --check
  fmt-check:
    cmds:
      - git diff --check
  test:integration:
    cmds:
      - '[[ ! -f "$TEST_CURRENT_WORK/fail-gate" ]]'
      - 'if [[ -f "$TEST_CURRENT_WORK/mutate-gate" ]]; then printf "Gate mutation\\n" >>plan.md; fi'
TASKS
git -C "$subject" add plan.md Taskfile.yml
git -C "$subject" commit -qm 'Fixture'
dispatch() { bash "$scripts/agent-dispatch" --repo "$subject" "$@"; }
reject() { if "$@" >/dev/null 2>&1; then
	printf 'Unexpected acceptance: %s\n' "$*" >&2
	exit 1
fi; }
# Hash synthetic fixture state in memory; rejection must not mutate it.
snapshot() { find "$work/state" -type f -exec sha256sum {} + | sort | sha256sum; }
reject_unchanged() {
	local before
	before="$(snapshot)"
	reject "$@"
	[[ "$before" == "$(snapshot)" ]]
}
# Deliberately malformed synthetic fixtures are never production owner state.
reject_fixture() {
	local path="$1" filter="$2" original
	shift 2
	original="$(<"$path")"
	jq "$filter" <<<"$original" >"$path"
	reject_unchanged "$@"
	printf '%s\n' "$original" >"$path"
}
# Preparation generates current context without launching a paid model.
dispatch init --run coordinator --assignment-file "$subject/plan.md" >/dev/null
context="$(dispatch coordinator status --run coordinator | jq -er .contextFile)"
coordinate() { AGENT_ROLE=coordinator bash "$scripts/agent-coordinate" --context "$context" "$@"; }
coordinate init --builders 1 --reviewers 2 --gates 1 --cpu 2 --memory 2 >/dev/null
# Coordinator acceptance is bound to the original approved brief, too.
printf 'Changed coordinator assignment\n' >"$subject/plan.md"
reject_unchanged coordinate status
reject_unchanged coordinate progress --stage changed
reject_unchanged dispatch init --run coordinator --assignment-file "$subject/plan.md"
printf 'Approved current-state-only fixture\n' >"$subject/plan.md"
coordinate task add --task unit --skill product-manager --approval-file "$subject/plan.md" --description-file "$subject/plan.md" --owned-path . --require-review bash:code \
	--gate 'task test:integration' >/dev/null
cat >"$work/idle" <<'RUNNER'
#!/usr/bin/env bash
set -euo pipefail
agent-work start >/dev/null
printf ready >"$TEST_CURRENT_WORK/ready"
while [[ ! -f "$TEST_CURRENT_WORK/stop" ]]; do sleep 0.05; done
printf stopped >"$TEST_CURRENT_WORK/stopped"
RUNNER
export TEST_CURRENT_WORK="$work"
reject_unchanged coordinate dispatch --task unit --run invalid --provider unsupported --runner "$work/idle"
for alias in ./modules/home modules//home modules/./home modules/home/ modules/other/../home; do
	reject_unchanged coordinate task add --task alias --skill product-manager --approval-file "$subject/plan.md" --owned-path "$alias"
done
# With spare capacity, path/resource exclusion must still prevent admission.
main_context="$context"
export AGENT_STATE_ROOT="$work/state/collisions"
context="$(dispatch init --run collisions --assignment-file "$subject/plan.md" | jq -er .contextFile)"
coordinate init --builders 2 --reviewers 2 --gates 1 --cpu 2 --memory 2 >/dev/null
coordinate task add --task owner --skill product-manager --approval-file "$subject/plan.md" --owned-path modules/home --resource shared --require-review bash:code >/dev/null
coordinate task add --task path-conflict --skill product-manager --approval-file "$subject/plan.md" --owned-path modules/home/child --require-review bash:code >/dev/null
coordinate task add --task resource-conflict --skill product-manager --approval-file "$subject/plan.md" --owned-path elsewhere --resource shared --require-review bash:code >/dev/null
coordinate dispatch --task owner --run owner --runner "$work/idle" >/dev/null
for ((n = 0; n < 100; n++)); do
	[[ ! -f "$work/ready" ]] || break
	sleep 0.1
done
[[ -f "$work/ready" ]]
reject_unchanged coordinate dispatch --task path-conflict --run collision --runner "$work/idle"
reject_unchanged coordinate dispatch --task resource-conflict --run collision --runner "$work/idle"
owner_context="$(coordinate inspect --run owner | jq -er .contextFile)"
reject env AGENT_ROLE=skill bash "$scripts/agent-work" --context "$owner_context" capacity request --wait 0s
coordinate collect --wait 0s >/dev/null
jq -e '.granted==true' "$(dirname "$owner_context")/grant.json" >/dev/null
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run owner | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
# An exited requester must not reclaim the gate just revoked by collect.
coordinate inspect --run owner | jq -e '.processState=="exited"' >/dev/null
coordinate collect --wait 0s >/dev/null
jq -e '.granted==false' "$(dirname "$owner_context")/grant.json" >/dev/null
mv "$work/stop" "$work/owner-stopped"
mv "$work/ready" "$work/owner-ready"
context="$main_context"
export AGENT_STATE_ROOT="$work/state"
coordinate dispatch --task unit --run builder --provider process --runner "$work/idle" >/dev/null
for ((n = 0; n < 100; n++)); do
	[[ ! -f "$work/ready" ]] || break
	sleep 0.1
done
[[ -f "$work/ready" ]]
coordinate inspect --run builder | jq -e '.processState=="running"' >/dev/null
worker_context="$(coordinate inspect --run builder | jq -er .contextFile)"
worker() { AGENT_ROLE=skill bash "$scripts/agent-work" --context "$worker_context" "$@"; }
pass_checks() {
	local id kind
	if worker criteria | jq -e 'any(.[];.validation.kind=="command")' >/dev/null; then
		reject worker capacity request --wait 0s
		coordinate collect --wait 0s >/dev/null
		worker capacity request --wait 0s >/dev/null
	fi
	while IFS=$'\t' read -r id kind; do
		if [[ "$kind" == command ]]; then
			worker run-check --criterion "$id" >/dev/null
		elif [[ "$(worker assignment | jq -r .activity)" == reviewing ]]; then worker check --criterion "$id" --result pass --note 'Synthetic fixture: plan.md and current source independently inspected' >/dev/null; fi
	done < <(worker criteria | jq -r 'to_entries[]|[.key,.value.validation.kind]|@tsv')
	worker capacity release >/dev/null
	coordinate collect --wait 0s >/dev/null
}
worker criteria | jq -e 'type=="object" and length>0' >/dev/null
worker_state="$(dirname "$worker_context")/state.json"
reject_unchanged coordinate accept --run builder
reject_unchanged coordinate dispatch --task unit --run competing --runner "$work/idle"
reject_unchanged env AGENT_ROLE=coordinator bash "$scripts/agent-work" --context "$worker_context" progress
reject_unchanged env AGENT_RUN_ID=stale AGENT_ROLE=skill bash "$scripts/agent-work" --context "$worker_context" progress
reject_unchanged worker progress --expect 999999
reject_fixture "$worker_state" '.workflow.runID="stale"' worker progress
reject_fixture "$worker_state" '.workflow.skill="bash-code-reviewer"' worker status
reject_fixture "$worker_state" '.workflow.criteria={invented:true}' worker status
reject_fixture "$worker_state" '.operation={criterion:"requirements",state:"running"}' worker progress
mkdir "$(dirname "$worker_context")/.lock"
reject_unchanged worker progress
rmdir "$(dirname "$worker_context")/.lock"
# Malformed JSON must not be repaired implicitly.
original="$(<"$worker_state")"
printf '{broken\n' >"$worker_state"
reject_unchanged worker status
printf '%s\n' "$original" >"$worker_state"
if [[ -z "${AGENT_TEST_COMMAND_DIR:-}" ]]; then
	mkdir -p "$work/changed-skills/product-manager"
	yq '.criteria.requirements="Changed acceptance meaning"' "$AGENT_SKILL_ROOT/product-manager/product-manager.template.yaml" >"$work/changed-skills/product-manager/product-manager.template.yaml"
	reject env AGENT_ROLE=skill AGENT_SKILL_ROOT="$work/changed-skills" bash "$scripts/agent-work" --context "$worker_context" check --criterion requirements --result pass
fi
printf 'Changed acceptance requirements\n' >"$subject/plan.md"
reject worker check --criterion requirements --result pass
printf 'Approved current-state-only fixture\n' >"$subject/plan.md"
reject worker check --criterion invented --result pass
worker status | jq -e 'all(.workflow.criteria[];.==null)' >/dev/null
worker block --note 'Current requirement clarification' >/dev/null
coordinate answer --run builder --note 'Continue the assigned criteria' >/dev/null
worker receive | jq -e '.workflow.state=="in-progress"' >/dev/null
reject worker capacity request --wait 0s
coordinate collect --wait 0s >/dev/null
worker capacity request --wait 0s >/dev/null
id="$(worker criteria | jq -r 'keys[0]')"
reject worker run-check --criterion "$id" --command 'printf DO_NOT_KEEP_OUTPUT; printf DO_NOT_KEEP_OUTPUT >&2'
worker capacity release >/dev/null
coordinate collect --wait 0s >/dev/null
while IFS= read -r file; do
	if grep DO_NOT_KEEP_OUTPUT "$file" >/dev/null; then
		printf 'Saved command output/history\n' >&2
		exit 1
	fi
done < <(find "$work/state" -type f)
before="$(find "$work/state" -type f | wc -l)"
for ((n = 0; n < 20; n++)); do worker progress --stage working >/dev/null; done
after="$(find "$work/state" -type f | wc -l)"
[[ "$before" == "$after" ]]
# Builder judgments stay pending, never self-approved. Candidate checks bind to source.
pass_checks
worker status | jq -e '.workflow.state=="in-progress" and all(.workflow.criteria[];.==null)' >/dev/null
builder_source="$(worker paths | jq -er .workspace)"
printf 'Candidate fixture\n' >"$builder_source/candidate.txt"
git -C "$builder_source" add candidate.txt
git -C "$builder_source" -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm 'Candidate fixture'
reject worker capacity request --wait 0s
coordinate collect --wait 0s >/dev/null
worker capacity request --wait 0s >/dev/null
worker finish >/dev/null
worker finish >/dev/null
# Terminal workflows cannot retain capacity even before their writer exits.
coordinate collect --wait 0s >/dev/null
jq -e '.granted==false' "$(dirname "$worker_context")/grant.json" >/dev/null
reject_unchanged coordinate accept --run builder
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate collect --wait 0s >/dev/null
	coordinate inspect --run builder | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
builder_dir="$(dirname "$worker_context")"
reject_fixture "$builder_dir/exit.json" '.exitCode=7' coordinate accept --run builder
# No known exit plus a nonmatching process identity is unknown, not success.
exit_fixture="$(<"$builder_dir/exit.json")"
printf '{}\n' >"$builder_dir/exit.json"
reject_unchanged coordinate accept --run builder
reject_unchanged coordinate dispatch --task unit --run uncertain --runner "$work/idle"
printf '%s\n' "$exit_fixture" >"$builder_dir/exit.json"
coordinate accept --run builder >/dev/null
reject coordinate task complete --task unit
# Independent review starts unchecked; builder checkboxes never pre-approve it.
mv "$work/stop" "$work/builder-stopped"
coordinate dispatch --task unit --skill bash-code-reviewer --run reviewer --provider process --runner "$work/idle" >/dev/null
review_context="$(coordinate inspect --run reviewer | jq -er .contextFile)"
AGENT_ROLE=skill bash "$scripts/agent-work" --context "$review_context" status | jq -e 'all(.workflow.criteria[];.==null)' >/dev/null
worker_context="$review_context"
worker assignment | jq -e '(.specification|has("builder") or has("reviews"))|not' >/dev/null
for ((n = 0; n < 100; n++)); do
	[[ "$(worker status | jq -r .workflow.state)" != in-progress ]] || break
	sleep 0.1
done
# The stopped builder still requests capacity; the live reviewer must get it.
reject worker capacity request --wait 0s
coordinate collect --wait 0s >/dev/null
worker capacity request --wait 0s >/dev/null
jq -e '.granted==false' "$builder_dir/grant.json" >/dev/null
worker capacity release >/dev/null
coordinate collect --wait 0s >/dev/null
pass_checks
id="$(worker criteria | jq -r 'keys[0]')"
worker check --criterion "$id" --result fail --note 'Specific current mismatch' >/dev/null
worker status | jq -e '.workflow.issue=="Specific current mismatch"' >/dev/null
worker finish >/dev/null
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run reviewer | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
coordinate accept --run reviewer >/dev/null
reject coordinate integrate --task unit
coordinate inspect --task unit | jq -e '.reviews["bash:code"].completed and (.reviews["bash:code"].met|not)' >/dev/null
# A fresh independent assessment replaces its slot, never appends an old verdict.
before="$(find "$work/state" -type f | wc -l)"
mv "$work/stop" "$work/reviewer-stopped"
coordinate dispatch --task unit --skill bash-code-reviewer --run replacement-review --provider process --runner "$work/idle" >/dev/null
worker_context="$(coordinate inspect --run replacement-review | jq -er .contextFile)"
for ((n = 0; n < 100; n++)); do
	[[ "$(worker status | jq -r .workflow.state)" != in-progress ]] || break
	sleep 0.1
done
worker status | jq -e 'all(.workflow.criteria[];.==null)' >/dev/null
pass_checks
worker finish >/dev/null
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run replacement-review | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
coordinate accept --run replacement-review >/dev/null
after="$(find "$work/state" -type f | wc -l)"
[[ "$before" == "$after" ]]
reject coordinate inspect --run reviewer
coordinate inspect --task unit | jq -e '.reviews["bash:code"].met' >/dev/null
# Replacing a passing reviewer invalidates acceptance immediately, even if the
# replacement exits successfully without completing or being accepted.
mv "$work/stop" "$work/replacement-stopped"
coordinate dispatch --task unit --skill bash-code-reviewer --run fresh-review --provider process --runner "$work/idle" >/dev/null
worker_context="$(coordinate inspect --run fresh-review | jq -er .contextFile)"
coordinate inspect --task unit | jq -e '.reviews["bash:code"]==null' >/dev/null
for ((n = 0; n < 100; n++)); do
	[[ "$(worker status | jq -r .workflow.state)" != in-progress ]] || break
	sleep 0.1
done
pass_checks
worker check --criterion requirements --result unverified >/dev/null
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run fresh-review | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
reject_unchanged coordinate integrate --task unit
reject_unchanged coordinate accept --run fresh-review
worker check --criterion requirements --result pass --note 'Synthetic fixture: source independently compared with approved brief' >/dev/null
worker finish >/dev/null
review_state="$(dirname "$worker_context")/state.json"
reject_fixture "$review_state" '.workflow.runID="stale"' coordinate accept --run fresh-review
reject_fixture "$review_state" '.workflow.skill="security-reviewer"' coordinate accept --run fresh-review
reject_fixture "$review_state" '.workflow.criteria={invented:true}' coordinate accept --run fresh-review
reject_fixture "$review_state" '.operation={criterion:"code",state:"running"}' coordinate accept --run fresh-review
# Frozen source identity is mandatory even when every checkbox is true.
review_source="$(worker paths | jq -er .workspace)"
printf 'changed\n' >"$review_source/plan.md"
reject_unchanged coordinate accept --run fresh-review
printf 'Approved current-state-only fixture\n' >"$review_source/plan.md"
review_commit="$(git -C "$review_source" rev-parse HEAD)"
git -C "$review_source" -c user.name=Fixture -c user.email=fixture@example.invalid commit --allow-empty -qm 'Different fixture source'
reject_unchanged coordinate accept --run fresh-review
git -C "$review_source" checkout -q --detach "$review_commit"
coordinate accept --run fresh-review >/dev/null
coordinate inspect --task unit | jq -e '.reviews["bash:code"].runID=="fresh-review"' >/dev/null
# Acceptance cannot outlive a mismatched current role/checklist.
reject_fixture "$review_state" '.workflow.runID="stale"' coordinate integrate --task unit
reject_fixture "$review_state" '.workflow.criteria|=map_values(false)' coordinate integrate --task unit
coordinate accept --run builder >/dev/null
# A new writer at the SAME commit still requires a fresh independent review.
coordinate dispatch --task unit --run new-builder --runner "$work/idle" >/dev/null
builder_context="$(coordinate inspect --run new-builder | jq -er .contextFile)"
for ((n = 0; n < 100; n++)); do
	AGENT_ROLE=skill bash "$scripts/agent-work" --context "$builder_context" status | jq -e '.workflow.state=="in-progress"' >/dev/null && break
	sleep 0.1
done
AGENT_ROLE=skill bash "$scripts/agent-work" --context "$builder_context" status | jq -e 'all(.workflow.criteria[];.==null)' >/dev/null
AGENT_ROLE=skill bash "$scripts/agent-work" --context "$builder_context" finish >/dev/null
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run new-builder | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
coordinate accept --run new-builder >/dev/null
reject_unchanged coordinate accept --run fresh-review
reject_unchanged coordinate integrate --task unit
# Even a correctly bound role must retain its frozen assignment base at accept
# and integration, not merely point at the current source directory.
mv "$work/stop" "$work/new-builder-stopped"
coordinate dispatch --task unit --skill bash-code-reviewer --run final-review --runner "$work/idle" >/dev/null
worker_context="$(coordinate inspect --run final-review | jq -er .contextFile)"
for ((n = 0; n < 100; n++)); do
	[[ "$(worker status | jq -r .workflow.state)" != in-progress ]] || break
	sleep 0.1
done
pass_checks
worker finish >/dev/null
printf stop >"$work/stop"
for ((n = 0; n < 100; n++)); do
	coordinate inspect --run final-review | jq -e '.processState=="exited"' >/dev/null && break
	sleep 0.1
done
# Move the current task candidate synthetically; old review source now matches
# HEAD, but its immutable assignment still names a different candidate.
task_file="$(dirname "$context")/tasks/unit/task.json"
original_task="$(<"$task_file")"
git -C "$review_source" -c user.name=Fixture -c user.email=fixture@example.invalid commit --allow-empty -qm 'New fixture candidate'
new_commit="$(git -C "$review_source" rev-parse HEAD)"
jq --arg commit "$new_commit" '.candidate.commit=$commit' <<<"$original_task" >"$task_file"
reject_unchanged coordinate accept --run final-review
printf '%s\n' "$original_task" >"$task_file"
git -C "$review_source" checkout -q --detach "$review_commit"
coordinate accept --run final-review >/dev/null
original_task="$(<"$task_file")"
git -C "$review_source" checkout -q --detach "$new_commit"
jq --arg commit "$new_commit" '.candidate.commit=$commit|.reviews["bash:code"].candidate=$commit' <<<"$original_task" >"$task_file"
reject_unchanged coordinate integrate --task unit
printf '%s\n' "$original_task" >"$task_file"
git -C "$review_source" checkout -q --detach "$review_commit"
# Gates run only after valid builder/review acceptance. Both failure modes must
# reject before advancing the target or marking the task integrated.
target_head="$(git -C "$subject" rev-parse HEAD)"
[[ "$target_head" != "$(git -C "$review_source" rev-parse HEAD)" ]]
printf 'fail\n' >"$work/fail-gate"
if gate_error="$(coordinate integrate --task unit 2>&1)"; then
	printf 'Failing integration gate was accepted\n' >&2
	exit 1
fi
[[ "$gate_error" == *'integration acceptance check failed'* ]]
[[ "$(git -C "$subject" rev-parse HEAD)" == "$target_head" ]]
coordinate inspect --task unit | jq -e '.integrated==false' >/dev/null
mv "$work/fail-gate" "$work/failed-gate-disabled"
printf 'mutate\n' >"$work/mutate-gate"
if gate_error="$(coordinate integrate --task unit 2>&1)"; then
	printf 'Source-mutating integration gate was accepted\n' >&2
	exit 1
fi
[[ "$gate_error" == *'acceptance command modified approved source'* ]]
[[ "$(git -C "$subject" rev-parse HEAD)" == "$target_head" ]]
coordinate inspect --task unit | jq -e '.integrated==false' >/dev/null
[[ "$(<"$review_source/plan.md")" == $'Approved current-state-only fixture\nGate mutation' ]]
printf 'Approved current-state-only fixture\n' >"$review_source/plan.md"
mv "$work/mutate-gate" "$work/mutating-gate-disabled"
coordinate integrate --task unit >/dev/null
coordinate task complete --task unit >/dev/null
while IFS= read -r id; do coordinate check --criterion "$id" >/dev/null; done < <(coordinate criteria | jq -r 'keys[]')
coordinate finish >/dev/null
dispatch coordinator status --run coordinator | jq -e '.state=="completed" and (has("children")|not) and (has("childCount")|not)' >/dev/null
# No action traces, archived reports, sessions, receipts, or raw logs exist.
[[ -z "$(find "$work/state" \( -name '*.log' -o -name '*.jsonl' -o -name native-sessions -o -name receipts -o -name artifacts -o -name outbox \) -print)" ]]
while IFS= read -r file; do
	jq -e '[..|objects|keys[]|select(.=="actions" or .=="history" or .=="reviewHistory" or .=="received")]|length==0' "$file" >/dev/null
done < <(find "$work/state" -name '*.json' -type f)
printf 'Current-state workflow passed: bounded updates, declared checkbox results, builder-to-independent-review barrier and no retained agent history.\n'
