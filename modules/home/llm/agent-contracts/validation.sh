#!/usr/bin/env bash
# Executable validation and current, source-bound independent assessments.
set -euo pipefail
agent_role_criteria() {
	local skill="$1" dir="${2:-}" criteria builder extra
	criteria="$(agent_criteria "$skill")"
	if [[ -n "$dir" && -f "$dir/assignment.json" ]] && jq -e '.activity=="reviewing"' "$dir/assignment.json" >/dev/null; then
		builder="$(jq -er .specification.skill "$dir/assignment.json")"
		extra="$(agent_criteria "$builder" | jq 'with_entries(select(.value.validation.kind=="review")|.key="acceptance.skill."+.key)')"
		criteria="$(jq -c --argjson extra "$extra" '.+$extra' <<<"$criteria")"
		extra="$(jq -c '.specification.acceptance//{}|with_entries(.key="acceptance.task."+.key)' "$dir/assignment.json")"
		criteria="$(jq -c --argjson extra "$extra" '.+$extra' <<<"$criteria")"
	fi
	printf '%s\n' "$criteria"
}
agent_source() {
	# Only committed, clean candidates can acquire passing validation. This also
	# rejects ignored tracked changes; generated ignored build outputs are allowed.
	[[ -z "$(git -C "$REPO" status --porcelain --untracked-files=all)" ]] || return 1
	git -C "$REPO" rev-parse HEAD
}
agent_is_task_command() { [[ "$1" =~ ^task\ [a-z][a-z0-9:_-]*$ ]]; }
agent_run_task() {
	local command="$1" file found=false
	agent_is_task_command "$command" || agent_fail 'validation must use a repository-root task target without arguments or directory overrides'
	for file in Taskfile.yml Taskfile.yaml Taskfile Taskfile.dist.yml Taskfile.dist.yaml Taskfile.dist; do
		[[ ! -f "$file" ]] || found=true
	done
	[[ "$found" == true ]] || return 2
	command -v task >/dev/null || return 127
	task "${command#task }"
}
agent_task_validations() {
	local skill="$1" reviews="$2" exclusions="$3" selected="$1" key role result='{}' commands
	while IFS= read -r key; do
		role="$(jq -er --arg key "$key" 'to_entries[]|select(.value.reviewKey==$key)|.key' "$AGENT_CONTRACT_ROOT/skills.json")"
		selected+=$'\n'"$role"
	done < <(jq -r '.[]' <<<"$reviews")
	while IFS= read -r role; do
		commands="$(agent_criteria "$role" | jq -c --arg skill "$role" 'with_entries(select(.value.validation.kind=="command")|.key=$skill+"."+.key|.value=.value.validation.command)')"
		result="$(jq -c --argjson commands "$commands" '.+$commands' <<<"$result")"
	done <<<"$selected"
	jq -c --argjson exclusions "$exclusions" 'with_entries(select(.key as $key|$exclusions|has($key)|not))' <<<"$result"
}
agent_validation_pairs() {
	local kind="$1" pair key value skill id criteria result='{}'
	shift
	for pair in "$@"; do
		[[ "$pair" == *=* ]] || agent_fail 'validation binding must be SKILL.CRITERION=VALUE'
		key="${pair%%=*}" value="${pair#*=}"
		skill="${key%%.*}" id="${key#*.}"
		[[ "$key" == *.* && "$value" =~ [^[:space:]] ]] || agent_fail 'empty validation key/value'
		[[ "$(agent_skill "$skill")" == "$skill" ]] || agent_fail 'use canonical validation skill'
		criteria="$(agent_criteria "$skill")"
		jq -e --arg id "$id" --arg kind "$kind" '.[$id].validation.kind=="command" and ($kind!="exclusion" or .[$id].validation.optional==true)' <<<"$criteria" >/dev/null || agent_fail 'unknown command criterion or required validation cannot be excluded'
		jq -e --arg key "$key" 'has($key)|not' <<<"$result" >/dev/null || agent_fail 'duplicate validation binding'
		if [[ "$kind" == exclusion ]]; then
			((${#value} <= 512)) || agent_fail 'inapplicability reason must be concise'
		else
			[[ "$value" == "$(jq -er --arg id "$id" '.[$id].validation.command' <<<"$criteria")" ]] || agent_fail 'command must match the standard root Task command in the template'
		fi
		result="$(jq -c --arg key "$key" --arg value "$value" '.[$key]=$value' <<<"$result")"
	done
	printf '%s\n' "$result"
}
agent_task_acceptance() {
	local pair key value result='{}'
	for pair in "${ACCEPTANCE[@]}"; do
		[[ "$pair" == *=* ]] || agent_fail 'acceptance must be ID=OBSERVABLE_OUTCOME'
		key="${pair%%=*}" value="${pair#*=}"
		agent_id "$key"
		[[ "$value" =~ [^[:space:]] ]] || agent_fail 'acceptance outcome required'
		jq -e --arg key "$key" 'has($key)|not' <<<"$result" >/dev/null || agent_fail 'duplicate acceptance criterion'
		result="$(jq -c --arg key "$key" --arg value "$value" '.[$key]={description:$value,validation:{kind:"review",method:"Compare the delivered artifact or observed scenario with this assigned outcome",passWhen:$value}}' <<<"$result")"
	done
	printf '%s\n' "$result"
}
agent_require_validations() {
	local skill="$1" spec="$2" id key expected
	while IFS= read -r id; do
		key="$skill.$id"
		expected="$(agent_criteria "$skill" | jq -er --arg id "$id" '.[$id].validation.command')"
		jq -e --arg key "$key" --arg expected "$expected" '(.validations[$key]==$expected) or (.exclusions[$key]|type=="string" and length>0)' <<<"$spec" >/dev/null || agent_fail "approved validation binding missing: $key"
	done < <(agent_criteria "$skill" | jq -r 'to_entries[]|select(.value.validation.kind=="command")|.key')
}
agent_task_inputs() { jq -c 'del(.state,.candidate,.builder,.reviews,.integrated)'; }
agent_same_inputs() {
	[[ "$(agent_task_inputs <<<"$1" | jq -Sc .)" == "$(jq -c .specification "$2/assignment.json" | agent_task_inputs | jq -Sc .)" ]] || agent_fail 'task validation/acceptance inputs changed; assign fresh work'
}
agent_refresh_validation() {
	local value="$1" criteria="$2" source='' active_skill="${SKILL:?}"
	if [[ "$active_skill" == delivery-coordinator ]]; then
		printf '%s\n' "$value"
		return
	fi
	source="$(agent_source)" || true
	if [[ "$(jq -r .workflow.state <<<"$value")" == completed ]]; then
		[[ -n "$source" && "$source" == "$(jq -r .workflow.revision.commit <<<"$value")" ]] || agent_fail 'completed validation belongs to different or dirty source'
	fi
	value="$(jq -c --arg source "$source" --argjson criteria "$criteria" '
	  reduce ($criteria|keys[]) as $id (.;
	    if .workflow.criteria[$id]!=null and (.validation[$id].source!=$source or $source=="")
	    then .workflow.criteria[$id]=null|del(.validation[$id]) else . end)
	' <<<"$value")"
	agent_verify_results "$value" "$criteria"
	printf '%s\n' "$value"
}
agent_verify_results() {
	local value="$1" criteria="$2" spec reviewer=false id command digests='{}'
	spec="$(jq -c .specification "$CTXDIR/assignment.json")"
	[[ "$(jq -r .activity "$CTXDIR/assignment.json")" != reviewing ]] || reviewer=true
	# Hash only commands with current results; assess the remaining rubrics in one
	# jq pass rather than launching parsers for every checkbox on every update.
	while IFS= read -r id; do
		command="$(jq -r --arg key "$SKILL.$id" '.validations[$key]//empty' <<<"$spec")"
		digests="$(jq -c --arg id "$id" --arg digest "$(printf '%s' "$command" | agent_hash)" '.[$id]=$digest' <<<"$digests")"
	done < <(jq -r --argjson criteria "$criteria" '.workflow.criteria|to_entries[]|select(.value!=null and .value!="not-applicable" and $criteria[.key].validation.kind=="command")|.key' <<<"$value")
	jq -e --argjson criteria "$criteria" --argjson spec "$spec" --argjson reviewer "$reviewer" --arg skill "$SKILL" --argjson digests "$digests" '
	  . as $state | all($criteria|to_entries[];
	    .key as $id | .value.validation as $rule |
	    $state.workflow.criteria[$id] as $result | $state.validation[$id] as $proof |
	    if $result==null then true
	    elif $rule.kind=="review" then
	      $reviewer and ($result|type=="boolean") and $proof.kind=="review"
	      and ($proof.note|type=="string" and test("\\S"))
	    elif $rule.kind=="command" and $result=="not-applicable" then
	      $rule.optional==true and $proof.kind=="not-applicable"
	      and ($proof.reason|type=="string" and length>0)
	      and $proof.reason==$spec.exclusions[$skill+"."+$id]
	    elif $rule.kind=="command" then
	      ($result|type=="boolean") and $proof.kind=="command"
	      and ($spec.validations[$skill+"."+$id]|type=="string" and length>0)
	      and $proof.commandDigest==$digests[$id]
	      and ($proof.exitCode|type=="number")
	      and $result==($proof.exitCode==0 and $proof.sourceUnchanged==true)
	    else false end)
	' <<<"$value" >/dev/null || agent_fail 'criterion lacks matching runner validation or independent assessment'
}

agent_validation_met() {
	# Builders submit review criteria unchecked. They are instantiated independently
	# in every required reviewer, never copied as a passing builder assertion.
	local value="$1" criteria="$2" reviewer="$3"
	jq -e --argjson criteria "$criteria" --argjson reviewer "$reviewer" '
	  . as $state | all($criteria|to_entries[];
	    .key as $id | if .value.validation.kind=="review" and ($reviewer|not)
	    then $state.workflow.criteria[$id]==null
	    elif $reviewer then ($state.workflow.criteria[$id]|type=="boolean" or .=="not-applicable")
	    else ($state.workflow.criteria[$id]==true or $state.workflow.criteria[$id]=="not-applicable") end)
	' <<<"$value" >/dev/null
}
agent_validate_result() {
	local id="$1" current="$2" definition kind key spec source command reason grant code checked note proof after owner_role="${ROLE:?}"
	definition="$(agent_role_criteria "$SKILL" "$CTXDIR" | jq -ce --arg id "$id" '.[$id]//error("Unknown criterion")')"
	kind="$(jq -r .validation.kind <<<"$definition")"
	note="${OPT[note]:-}"
	((${#note} <= 512)) || agent_fail 'current criterion note must be concise'
	if [[ "$kind" == state ]]; then
		[[ "$owner_role" == coordinator && -z "${OPT[result]:-${OPT[checked]:-}}" && "$OP" != run-check ]] || agent_fail 'coordinator criteria are derived, not manually attested'
		checked=false
		if agent_coord_validation "$id"; then checked=true; fi
		jq -c --arg id "$id" --argjson checked "$checked" '.workflow.criteria[$id]=$checked' <<<"$current"
		return
	fi
	source="$(agent_source)" || agent_fail 'commit the candidate and preserve a clean source before validation'
	if [[ "$kind" == command ]]; then
		[[ "$OP" == run-check ]] || agent_fail 'command criteria require run-check; no manual result override'
		spec="$(jq -c .specification "$CTXDIR/assignment.json")"
		key="$SKILL.$id"
		command="$(jq -r --arg key "$key" '.validations[$key]//empty' <<<"$spec")"
		reason="$(jq -r --arg key "$key" '.exclusions[$key]//empty' <<<"$spec")"
		[[ -z "${OPT[result]:-${OPT[checked]:-}}" ]] || agent_fail 'runner determines command results'
		[[ -z "${OPT[command]:-}" || "${OPT[command]}" == "$command" ]] || agent_fail 'worker command differs from the approved validation binding'
		if [[ -n "$reason" ]]; then
			[[ "$(jq -r .validation.optional <<<"$definition")" == true && -z "$command" ]] || agent_fail 'invalid inapplicability binding'
			checked='"not-applicable"'
			proof="$(jq -cn --arg source "$source" --arg reason "$reason" '{kind:"not-applicable",source:$source,reason:$reason}')"
		else
			[[ -n "$command" && "$command" == "$(jq -er .validation.command <<<"$definition")" ]] || agent_fail 'standard template Task command is missing or changed; validation is blocked'
			grant="$(agent_json "$CTXDIR/grant.json")"
			jq -e --arg run "$RUN" '.runID==$run and .granted==true' <<<"$grant" >/dev/null || agent_fail 'current capacity grant required'
			jq -c --arg id "$id" '.operation={criterion:$id,state:"running"}' <<<"$current" | agent_atomic "$STATE"
			code=0
			(
				cd "$REPO"
				GOMAXPROCS="$(jq -r .cpu <<<"$grant")"
				NIX_BUILD_CORES="$GOMAXPROCS"
				export GOMAXPROCS NIX_BUILD_CORES
				agent_run_task "$command"
			) </dev/null >/dev/null 2>&1 || code=$?
			after="$(agent_source)" || after=''
			checked=false
			[[ "$code" != 0 || "$source" != "$after" ]] || checked=true
			proof="$(jq -cn --arg source "$source" --arg digest "$(printf '%s' "$command" | agent_hash)" --argjson code "$code" --argjson stable "$([[ "$source" == "$after" ]] && printf true || printf false)" '{kind:"command",source:$source,commandDigest:$digest,exitCode:$code,sourceUnchanged:$stable}')"
		fi
	else
		[[ "$OP" != run-check && "$(jq -r .activity "$CTXDIR/assignment.json")" == reviewing ]] || agent_fail 'judgment criteria require an independent reviewer, not a builder attestation'
		case "${OPT[result]:-${OPT[checked]:-}}" in pass | true) checked=true ;; fail | false) checked=false ;; unverified | null) checked=null ;; *) agent_fail '--result must be pass, fail or unverified' ;; esac
		[[ "$checked" == null || "$note" =~ [^[:space:]] ]] || agent_fail 'independent assessment requires a concise source/scenario reference and observed result'
		proof="$(jq -cn --arg source "$source" --arg note "$note" '{kind:"review",source:$source,note:$note}')"
	fi
	jq -c --arg id "$id" --argjson checked "$checked" --argjson proof "$proof" --arg note "$note" '.workflow.criteria[$id]=$checked|.validation[$id]=$proof|.operation=null|if $note!="" then .workflow.issue=$note else . end' <<<"$current"
}
agent_coord_validation() {
	local id="$1" index="$CTXDIR/coordination.json" file spec dir
	[[ -f "$index" ]] || return 1
	case "$id" in
	resources) jq -e 'all(.limits[];type=="number" and .>0)' "$index" >/dev/null ;;
	ownership) while IFS= read -r file; do jq -e '.ownedPaths|length>0' "$file" >/dev/null || return 1; done < <(jq -r '.tasks[]' "$index") ;;
	dependencies) while IFS= read -r file; do
		while IFS= read -r dir; do [[ -f "$(agent_task_file "$dir")" ]] || return 1; done < <(jq -r '.dependencies[]' "$file")
	done < <(jq -r '.tasks[]' "$index") ;;
	builders) while IFS= read -r file; do jq -e '.builder.completed==true' "$file" >/dev/null || return 1; done < <(jq -r '.tasks[]' "$index") ;;
	reviews | fixes) while IFS= read -r file; do
		spec="$(agent_json "$file")"
		(agent_accepted_reviews "$spec" "$index") >/dev/null 2>&1 || return 1
	done < <(jq -r '.tasks[]' "$index") ;;
	integration | requirements) while IFS= read -r file; do
		jq -e '.state=="completed" and .integrated==true' "$file" >/dev/null || return 1
		git -C "$REPO" merge-base --is-ancestor "$(jq -r .candidate.commit "$file")" HEAD || return 1
	done < <(jq -r '.tasks[]' "$index") ;;
	boundaries) while IFS= read -r dir; do (agent_stopped "$dir") >/dev/null 2>&1 || return 1; done < <(jq -r '.roles[]' "$index") ;;
	*) agent_fail 'unknown coordinator state validator' ;;
	esac
}
