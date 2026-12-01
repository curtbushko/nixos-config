#!/usr/bin/env bash
# Current role state and skill-template checkboxes; no activity/event archive.
set -euo pipefail
# shellcheck source=validation.sh
source "$AGENT_CONTRACT_ROOT/validation.sh"
agent_fail() {
	printf 'agent-%s: %s\n' "${OWNER:-work}" "$*" >&2
	exit 1
}
agent_id() { [[ "$1" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$ ]] || agent_fail 'invalid identifier'; }
agent_hash() { sha256sum | {
	read -r digest _
	printf '%s\n' "$digest"
}; }
agent_uuid() { uuidgen | tr '[:upper:]' '[:lower:]'; }
agent_now() { date -u '+%Y-%m-%dT%H:%M:%SZ'; }
agent_assert_path() {
	local path="$1" current="$ROOT" rest part
	[[ "$path" == "$ROOT/"* && "$(realpath -m "$path")" == "$path" ]] || agent_fail 'path escapes owned state root'
	rest="${path#"$ROOT/"}"
	while [[ -n "$rest" ]]; do
		part="${rest%%/*}"
		current="$current/$part"
		[[ ! -L "$current" ]] || agent_fail 'symlink in owned state path'
		if [[ "$rest" == */* ]]; then rest="${rest#*/}"; else rest=''; fi
	done
}
agent_json() {
	agent_assert_path "$1"
	jq -se 'if length==1 and (.[0]|type=="object") then .[0] else error("Expected one object") end' "$1"
}
agent_atomic() {
	local path="$1" value
	agent_assert_path "$path"
	value="$(jq -cse 'if length==1 and (.[0]|type=="object") then .[0] else error("Expected one object") end')" || agent_fail 'invalid current-state write'
	mkdir -p "$(dirname "$path")"
	# One pending replacement, never dated backups or archived failed writes.
	printf '%s\n' "$value" >"$path.pending"
	mv "$path.pending" "$path"
}
agent_lock() {
	[[ -z "${LOCK:-}" ]] || agent_fail 'nested owner lock'
	agent_assert_path "$1/.lock"
	mkdir "$1/.lock" 2>/dev/null || agent_fail 'owner busy or interrupted; no automatic takeover'
	LOCK="$1/.lock"
	trap agent_unlock EXIT
}
agent_unlock() { if [[ -n "${LOCK:-}" ]]; then
	rmdir "$LOCK"
	LOCK=''
fi; }
agent_notify() {
	agent_assert_path "$1/wake"
	touch "$1/wake"
	[[ ! -p "$1/notify" ]] || printf x | dd of="$1/notify" oflag=nonblock status=none 2>/dev/null || true
}
agent_fifo() {
	agent_assert_path "$1/notify"
	mkdir -p "$1"
	[[ -p "$1/notify" ]] || mkfifo "$1/notify"
}
agent_wait() {
	local byte fd
	exec {fd}<>"$1/notify"
	IFS= read -r -n 1 -t "$2" -u "$fd" byte || true
	: "$byte"
	exec {fd}>&-
}
agent_seconds() {
	local n="${1:-0s}"
	n="${n%s}"
	[[ "$n" =~ ^[0-9]+$ && "$n" -le 300 ]] || agent_fail 'wait must be 0..300s'
	printf '%s\n' "$n"
}
agent_need() { [[ -n "${OPT[$1]:-}" ]] || agent_fail "--$1 is required"; }
agent_skill() {
	local mode canonical
	mode="$(jq -er --arg skill "$1" '.[$skill].mode' "$AGENT_CONTRACT_ROOT/skills.json")" || agent_fail 'unknown skill'
	canonical="$1"
	if [[ "$mode" == alias ]]; then
		canonical="$(jq -er --arg skill "$1" '.[$skill].canonical' "$AGENT_CONTRACT_ROOT/skills.json")"
		mode=dispatchable
	fi
	[[ "$mode" == dispatchable && "$canonical" != director ]] || agent_fail 'not a direct skill; no nested coordinator'
	printf '%s\n' "$canonical"
}
# Normalize authored YAML only; mutable runtime records remain JSON.
agent_template() {
	yq -o=json '.' "$1" | jq -cse 'if length==1 and (.[0]|type=="object") then .[0] else error("Expected one YAML template object") end'
}
agent_criteria() {
	agent_template "$AGENT_SKILL_ROOT/$1/$1.template.yaml" | jq -ce '.criteria|if type=="object" and length>0 and all(to_entries[];(.key|test("^[a-zA-Z0-9._-]+$")) and (.value|type=="object" and (.description|type=="string" and length>0) and (.validation.kind|IN("command","review","state")) and (if .validation.kind=="command" then (.validation.optional|type=="boolean") and (.validation.command|type=="string" and test("^task [a-z][a-z0-9:_-]*$")) elif .validation.kind=="review" then (.validation.method|type=="string" and length>0) and (.validation.passWhen|type=="string" and length>0) else true end))) then . else error("Skill template needs declared criteria") end'
}
agent_new_workflow() {
	local criteria
	criteria="$(agent_role_criteria "$1" "${4:-}")"
	jq -cn --arg skill "$1" --arg run "$2" --arg task "$3" --argjson criteria "$criteria" '{workflow:{runID:$run,recordRef:$task,skill:$skill,state:"pending",stage:null,criteria:($criteria|map_values(null)),issue:null,revision:null},sequence:0,operation:null,validation:{}}'
}
agent_verify_spec() {
	local spec="$1" key path digest
	[[ "$(agent_criteria "$(jq -er .skill <<<"$spec")" | jq -Sc . | agent_hash)" == "$(jq -er .skillCriteriaDigest <<<"$spec")" ]] || agent_fail 'task skill validation contract changed'
	for key in approval description; do
		path="$(jq -r --arg key "${key}Ref" '.[$key]' <<<"$spec")"
		digest="$(jq -r --arg key "${key}Digest" '.[$key]' <<<"$spec")"
		[[ -f "$path" && ! -L "$path" && "$(agent_hash <"$path")" == "$digest" ]] || agent_fail 'assigned requirements changed; reassess current criteria'
	done
}
agent_current() {
	local value
	value="$(agent_json "$STATE")"
	[[ "$(agent_criteria "$SKILL" | jq -Sc . | agent_hash)" == "$(jq -r .criteriaDigest <<<"$CONTEXT")" ]] || agent_fail 'assigned skill criteria changed; assign fresh work'
	if [[ "$(jq -r .role <<<"$CONTEXT")" == coordinator ]]; then
		local assignment
		assignment="$(jq -er .assignmentRef <<<"$CONTEXT")"
		[[ -f "$assignment" && ! -L "$assignment" && "$(agent_hash <"$assignment")" == "$(jq -er .assignmentDigest <<<"$CONTEXT")" ]] || agent_fail 'coordinator assignment changed'
	else
		[[ "$(agent_json "$CTXDIR/assignment.json" | jq -Sc . | agent_hash)" == "$(jq -er .assignmentDigest <<<"$CONTEXT")" ]] || agent_fail 'current assignment changed'
		agent_verify_spec "$(jq -c .specification "$CTXDIR/assignment.json")"
	fi
	jq -e --arg run "$RUN" --arg skill "$SKILL" --arg record "$(jq -r '.recordRef//.assignmentRef' <<<"$CONTEXT")" --argjson criteria "$(agent_role_criteria "$SKILL" "$CTXDIR")" --argjson common "$(agent_template "$AGENT_CONTRACT_ROOT/workflow-common.template.yaml")" '
		.workflow.runID==$run and .workflow.skill==$skill and .workflow.recordRef==$record
		and ((.workflow.criteria|keys)==($criteria|keys))
		and all(.workflow.criteria[];.==null or type=="boolean" or .=="not-applicable")
		and (.workflow.state as $state|$common.states|index($state)!=null)
		and (.sequence|type=="number" and floor==. and .>=0)
		and (.operation==null or (.operation|type=="object"))' <<<"$value" >/dev/null || agent_fail 'invalid current workflow identity/checklist'
	agent_refresh_validation "$value" "$(agent_role_criteria "$SKILL" "$CTXDIR")"
}
agent_store() {
	local value="$1" criteria
	criteria="$(agent_role_criteria "$SKILL" "$CTXDIR")"
	jq -e --arg run "$RUN" --arg skill "$SKILL" --argjson criteria "$criteria" --argjson common "$(agent_template "$AGENT_CONTRACT_ROOT/workflow-common.template.yaml")" '.workflow.runID==$run and .workflow.skill==$skill and ((.workflow.criteria|keys)==($criteria|keys)) and all(.workflow.criteria[];.==null or type=="boolean" or .=="not-applicable") and (.workflow.state as $state|$common.states|index($state)!=null)' <<<"$value" >/dev/null || agent_fail 'invalid current workflow/checklist'
	jq -c '.sequence+=1' <<<"$value" | agent_atomic "$STATE"
	agent_notify "$(jq -r .parentDir <<<"$CONTEXT")"
}
agent_runtime() {
	local dir="$1" handle exit run stamp
	handle="$(agent_json "$dir/runtime.json")"
	run="$(jq -r .runID <<<"$handle")"
	if [[ -f "$dir/exit.json" ]]; then
		exit="$(agent_json "$dir/exit.json")"
		if jq -e --arg run "$run" '.runID==$run and (.exitCode|type=="number" and floor==.)' <<<"$exit" >/dev/null; then
			jq -c --argjson exit "$exit" '.+{processState:"exited",exitCode:$exit.exitCode}' <<<"$handle"
			return
		fi
	fi
	stamp="$(ps -p "$(jq -r .pid <<<"$handle")" -o lstart= 2>/dev/null || true)"
	if [[ -n "$stamp" && "$stamp" == "$(jq -r .startIdentity <<<"$handle")" ]]; then
		jq -c '.+{processState:"running",exitCode:null}' <<<"$handle"
	else jq -c '.+{processState:"unknown",exitCode:null}' <<<"$handle"; fi
}
agent_stopped() { agent_runtime "$1" | jq -e '.processState=="exited" and .exitCode==0' >/dev/null || agent_fail 'successful writer exit not observed'; }
agent_preflight() {
	local runner="$1" model="$2"
	[[ "${OPT[provider]:-process}" == process ]] || agent_fail 'current-only managed execution uses process provider; no terminal transcript capture'
	if [[ -n "$runner" ]]; then [[ -f "$runner" && ! -L "$runner" ]] || agent_fail 'runner must be a regular file'; else
		command -v pi >/dev/null || agent_fail 'Pi unavailable'
		[[ -n "$model" ]] || agent_fail '--model is required'
	fi
}
agent_launch() {
	local dir="$1" runner="$2" model="$3" allow_failed_start="${4:-false}" pid stamp
	agent_preflight "$runner" "$model"
	if [[ -f "$dir/runtime.json" ]]; then
		if [[ "$allow_failed_start" == true ]]; then agent_runtime "$dir" | jq -e '.processState=="exited" and (.exitCode|type=="number")' >/dev/null || agent_fail 'startup exit is not known'; else agent_stopped "$dir"; fi
	fi
	jq -cn --arg run "$(jq -r .runID "$dir/context.json")" '{runID:$run,processState:"starting"}' | agent_atomic "$dir/exit.json"
	jq -cn --arg path "$AGENT_BIN_DIR:$PATH" --arg bin "$AGENT_BIN_DIR" --arg skills "$AGENT_SKILL_ROOT" --arg worktree "$(jq -r .repo "$dir/context.json")" --arg runner "$runner" --arg model "$model" --arg thinking "${OPT[thinking]:-medium}" '{path:$path,binDir:$bin,skillRoot:$skills,worktree:$worktree,runner:$runner,model:$model,thinking:$thinking,provider:"process"}' | agent_atomic "$dir/launch.json"
	# Startup marker is current launch state, not a history entry.
	printf '{}\n' | agent_atomic "$dir/startup.json"
	nohup bash "$AGENT_CONTRACT_ROOT/execute.sh" "$dir/context.json" >/dev/null 2>&1 &
	pid=$!
	stamp="$(ps -p "$pid" -o lstart= 2>/dev/null || true)"
	jq -cn --arg run "$(jq -r .runID "$dir/context.json")" --argjson pid "$pid" --arg stamp "$stamp" '{runID:$run,pid:$pid,startIdentity:$stamp}' | agent_atomic "$dir/runtime.json"
}
agent_parse_current() {
	OWNER="$1"
	shift
	declare -gA OPT=()
	OWNED=()
	DEPS=()
	REVIEWS=()
	GATES=()
	REQUIREMENTS=()
	RESOURCES=()
	LANGUAGES=()
	VALIDATIONS=()
	EXCLUSIONS=()
	ACCEPTANCE=()
	OP=''
	ROOT=''
	CONTEXT_FILE="${AGENT_CONTEXT_FILE:-}"
	REPO=''
	while (($#)); do
		case "$1" in
		--help | -h)
			printf 'agent-%s: current state and skill-template checkboxes only.\nGuide: %s/USAGE.md\n' "$OWNER" "$AGENT_CONTRACT_ROOT"
			exit 0
			;;
		--context)
			CONTEXT_FILE="${2:?context required}"
			shift 2
			;;
		--repo)
			REPO="${2:?repo required}"
			shift 2
			;;
		--state-root)
			AGENT_STATE_ROOT="${2:?root required}"
			shift 2
			;;
		--validation)
			VALIDATIONS+=("${2:?binding required}")
			shift 2
			;;
		--not-applicable)
			EXCLUSIONS+=("${2:?reason required}")
			shift 2
			;;
		--acceptance)
			ACCEPTANCE+=("${2:?outcome required}")
			shift 2
			;;
		--owned-path)
			OWNED+=("${2:?path required}")
			shift 2
			;;
		--dependency)
			DEPS+=("${2:?dependency required}")
			shift 2
			;;
		--require-review)
			REVIEWS+=("${2:?review required}")
			shift 2
			;;
		--language)
			LANGUAGES+=("${2:?language required}")
			shift 2
			;;
		--gate)
			GATES+=("${2:?gate required}")
			shift 2
			;;
		--requirement)
			REQUIREMENTS+=("${2:?requirement required}")
			shift 2
			;;
		--resource)
			RESOURCES+=("${2:?resource required}")
			shift 2
			;;
		--run | --task | --plan | --skill | --model | --thinking | --provider | --runner | --worktree | --wait | --criterion | --command | --result | --checked | --stage | --to | --builders | --reviewers | --gates | --cpu | --memory | --commit | --tree | --note | --expect | --parent | --order)
			OPT["${1#--}"]="${2:?value required}"
			shift 2
			;;
		--assignment-file | --approval-file | --description-file | --reason-file | --summary-file)
			[[ -f "${2:?file required}" && ! -L "$2" ]] || agent_fail 'input must be a regular file'
			OPT["${1#--}"]="$(realpath "$2")"
			shift 2
			;;
		--*) agent_fail "unsupported option $1; no history/replay/archive API" ;;
		*)
			if [[ -z "$OP" ]]; then OP="$1"; elif [[ "$OP" == coordinator || "$OP" == task || "$OP" == result || "$OP" == capacity ]]; then OP="$OP.$1"; else agent_fail 'unexpected argument'; fi
			shift
			;;
		esac
	done
	case "$OWNER" in dispatch) ROLE=dispatcher ;; coordinate) ROLE=coordinator ;; work) ROLE=skill ;; esac
	[[ -z "${AGENT_ROLE:-}" || "$AGENT_ROLE" == "$ROLE" ]] || agent_fail 'wrong ownership role'
	if [[ "$OWNER" == dispatch ]]; then
		[[ -n "$REPO" ]] || agent_fail '--repo required'
		REPO="$(git -C "$REPO" rev-parse --show-toplevel)"
		ROOT="$(realpath -m "${AGENT_STATE_ROOT:-${XDG_STATE_HOME:-$HOME/.local/state}/agent-current/$(printf '%s' "$REPO" | agent_hash)}")"
		[[ ! -L "$ROOT" ]] || agent_fail 'symlink state root'
		CTXDIR="$ROOT/coordinator"
	else
		[[ -f "$CONTEXT_FILE" && ! -L "$CONTEXT_FILE" ]] || agent_fail 'generated context required'
		ROOT="$(jq -er .root "$CONTEXT_FILE")"
		agent_assert_path "$CONTEXT_FILE"
		CONTEXT="$(agent_json "$CONTEXT_FILE")"
		[[ "$(jq -r .retention <<<"$CONTEXT")" == current && "$(jq -r .role <<<"$CONTEXT")" == "$ROLE" ]] || agent_fail 'wrong context or historical protocol; no implicit migration'
		RUN="$(jq -er .runID <<<"$CONTEXT")"
		SKILL="$(jq -er .skill <<<"$CONTEXT")"
		REPO="$(jq -er .repo <<<"$CONTEXT")"
		CTXDIR="$(dirname "$CONTEXT_FILE")"
		[[ -z "${AGENT_RUN_ID:-}" || "$AGENT_RUN_ID" == "$RUN" ]] || agent_fail 'stale execution identity'
	fi
	STATE="$CTXDIR/state.json"
}
agent_array() { printf '%s\n' "$@" | jq -Rsc 'split("\n")|map(select(length>0))'; }
agent_dispatch_current() {
	local run context state status allow_failed_start=false
	case "$OP" in
	init | coordinator.prepare | coordinator.start)
		if [[ "$OP" == coordinator.start ]]; then agent_preflight "${OPT[runner]:-}" "${OPT[model]:-}"; fi
		agent_need assignment-file
		run="${OPT[run]:-$(agent_uuid)}"
		agent_id "$run"
		mkdir -p "$CTXDIR"
		agent_lock "$CTXDIR"
		if [[ -f "$CTXDIR/context.json" ]]; then
			context="$(agent_json "$CTXDIR/context.json")"
			if [[ "$(jq -r .runID <<<"$context")" == "$run" ]]; then
				[[ "$(agent_hash <"${OPT["assignment-file"]}")" == "$(jq -er .assignmentDigest <<<"$context")" ]] || agent_fail 'current coordinator assignment changed'
			fi
			if [[ "$(jq -r .runID <<<"$context")" != "$run" ]]; then
				agent_runtime "$CTXDIR" | jq -e '.processState=="exited" and (.exitCode|type=="number")' >/dev/null || agent_fail 'coordinator is live/unknown; do not replace it'
				[[ ! -f "$CTXDIR/coordination.json" ]] || agent_fail 'initialized coordinator scope cannot be implicitly replaced; use a fresh authorized state root'
				jq -e '.workflow.state=="pending" and all(.workflow.criteria[];.==null)' "$STATE" >/dev/null || agent_fail 'startup already changed current work'
				allow_failed_start=true
			else
				[[ "$(jq -r .assignmentRef <<<"$context")" == "${OPT["assignment-file"]}" ]] || agent_fail 'current identity has a different assignment'
				if [[ "$OP" != coordinator.start ]]; then
					agent_unlock
					jq -cn --arg context "$CTXDIR/context.json" '{contextFile:$context}'
					return
				fi
				[[ ! -f "$CTXDIR/runtime.json" ]] || agent_fail 'coordinator already launched; never relaunch on uncertainty'
			fi
		fi
		jq -cn --arg root "$ROOT" --arg repo "$REPO" --arg run "$run" --arg assignment "${OPT["assignment-file"]}" --arg assignmentDigest "$(agent_hash <"${OPT["assignment-file"]}")" --arg parent "$ROOT" --arg criteriaDigest "$(agent_criteria director | jq -Sc . | agent_hash)" '{root:$root,repo:$repo,runID:$run,role:"coordinator",skill:"director",assignmentRef:$assignment,assignmentDigest:$assignmentDigest,parentDir:$parent,runtimeDir:$parent,criteriaDigest:$criteriaDigest,retention:"current"}' | agent_atomic "$CTXDIR/context.json"
		agent_new_workflow director "$run" "${OPT["assignment-file"]}" | agent_atomic "$STATE"
		agent_fifo "$ROOT"
		agent_fifo "$CTXDIR"
		if [[ "$OP" == coordinator.start ]]; then agent_launch "$CTXDIR" "${OPT[runner]:-}" "${OPT[model]:-}" "$allow_failed_start"; fi
		agent_unlock
		jq -cn --arg context "$CTXDIR/context.json" '{contextFile:$context}'
		;;
	coordinator.answer)
		agent_need note
		((${#OPT[note]} <= 512)) || agent_fail 'current input must be concise'
		context="$(agent_json "$CTXDIR/context.json")"
		jq -cn --arg run "$(jq -r .runID <<<"$context")" --arg id "$(agent_uuid)" --arg note "${OPT[note]}" '{runID:$run,id:$id,kind:"answer",note:$note}' | agent_atomic "$CTXDIR/input.json"
		agent_notify "$CTXDIR"
		printf '{"currentInput":true}\n'
		;;
	coordinator.status | coordinator.collect)
		context="$(agent_json "$CTXDIR/context.json")"
		[[ -z "${OPT[run]:-}" || "${OPT[run]}" == "$(jq -r .runID <<<"$context")" ]] || agent_fail 'not the current coordinator'
		if [[ "$OP" == coordinator.collect && "${OPT[wait]:-0s}" != 0s ]]; then agent_wait "$ROOT" "$(agent_seconds "${OPT[wait]}")"; fi
		state="$(agent_json "$STATE")"
		if [[ -f "$CTXDIR/runtime.json" ]]; then status="$(agent_runtime "$CTXDIR")"; else status='{"processState":"unlaunched","exitCode":null}'; fi
		jq -cn --arg context "$CTXDIR/context.json" --argjson state "$state" --argjson status "$status" '{contextFile:$context,runID:$state.workflow.runID,processState:$status.processState,exitCode:$status.exitCode,state:$state.workflow.state,criteria:$state.workflow.criteria,issue:$state.workflow.issue}'
		;;
	*) agent_fail 'unsupported dispatcher operation' ;;
	esac
}
agent_worker_current() {
	local current next id seconds deadline input reviewer source
	current="$(agent_current)"
	case "$OP" in
	criteria)
		agent_role_criteria "$SKILL" "$CTXDIR"
		return
		;;
	assignment)
		agent_json "$CTXDIR/assignment.json"
		return
		;;
	paths)
		jq -cn --arg context "$CONTEXT_FILE" --arg state "$STATE" --arg workspace "$REPO" '{context:$context,state:$state,workspace:$workspace}'
		return
		;;
	status)
		agent_current
		return
		;;
	esac
	agent_lock "$CTXDIR"
	current="$(agent_current)"
	[[ -z "${OPT[expect]:-}" || "${OPT[expect]}" == "$(jq -r .sequence <<<"$current")" ]] || agent_fail 'stale current-state sequence'
	if [[ "$(jq -r .workflow.state <<<"$current")" == completed ]]; then
		[[ "$OP" == finish ]] || agent_fail 'completed workflow is immutable; assign a fresh run'
		agent_unlock
		jq -c .workflow <<<"$current"
		return
	fi
	case "$(jq -r .workflow.state <<<"$current")" in failed | cancelled) agent_fail 'terminal workflow; assign a fresh run' ;; esac
	[[ "$(jq -r .operation <<<"$current")" == null ]] || agent_fail 'check interrupted or in progress; do not repeat uncertain effects'
	next="$current"
	case "$OP" in
	receive)
		if [[ -f "$CTXDIR/input.json" ]]; then
			input="$(agent_json "$CTXDIR/input.json")"
			[[ "$(jq -r .runID <<<"$input")" == "$RUN" ]] || agent_fail 'stale parent input'
			if [[ "$(jq -r .id <<<"$input")" != "$(jq -r '.lastInputID//empty' <<<"$current")" ]]; then
				case "$(jq -r .kind <<<"$input")" in
				answer) next="$(jq -c '.workflow.state="in-progress"|.workflow.issue=null' <<<"$current")" ;;
				cancel) next="$(jq -c --arg issue "$(jq -r .note <<<"$input")" '.workflow.state="cancelled"|.workflow.issue=$issue' <<<"$current")" ;;
				*) agent_fail 'invalid current parent instruction' ;;
				esac
				next="$(jq -c --arg id "$(jq -r .id <<<"$input")" '.lastInputID=$id' <<<"$next")"
			fi
		fi
		;;
	start | resume)
		[[ "$(jq -r .workflow.state <<<"$current")" == pending || "$(jq -r .workflow.state <<<"$current")" == blocked ]] || agent_fail 'workflow is not pending/blocked'
		next="$(jq -c '.workflow.state="in-progress"|.workflow.issue=null' <<<"$current")"
		;;
	progress) next="$(jq -c --arg stage "${OPT[stage]:-working}" '.workflow.stage=$stage' <<<"$current")" ;;
	block | fail)
		agent_need note
		next="$(jq -c --arg issue "${OPT[note]}" --arg state "$(if [[ "$OP" == block ]]; then printf blocked; else printf failed; fi)" '.workflow.state=$state|.workflow.issue=$issue' <<<"$current")"
		;;
	check | result.check | run-check)
		[[ "$(jq -r .workflow.state <<<"$current")" == in-progress ]] || agent_fail 'start work before checking criteria'
		agent_need criterion
		id="${OPT[criterion]}"
		jq -e --arg id "$id" '.workflow.criteria|has($id)' <<<"$current" >/dev/null || agent_fail 'criterion not declared in skill template'
		next="$(agent_validate_result "$id" "$current")"
		;;
	result.revision)
		agent_need commit
		agent_need tree
		[[ "$(git -C "$REPO" rev-parse "${OPT[commit]}^{tree}")" == "${OPT[tree]}" ]] || agent_fail 'revision mismatch'
		next="$(jq -c --arg commit "${OPT[commit]}" --arg tree "${OPT[tree]}" '.workflow.revision={commit:$commit,tree:$tree}' <<<"$current")"
		;;
	finish)
		reviewer=false
		[[ "$(jq -r .activity "$CTXDIR/assignment.json")" != reviewing ]] || reviewer=true
		agent_validation_met "$current" "$(agent_role_criteria "$SKILL" "$CTXDIR")" "$reviewer" || agent_fail 'required local validation or independent assessment is incomplete'
		source="$(agent_source)" || agent_fail 'candidate must be clean and committed before submission'
		next="$(jq -c --arg commit "$source" --arg tree "$(git -C "$REPO" rev-parse 'HEAD^{tree}')" '.workflow.state="completed"|.workflow.stage=null|.workflow.revision={commit:$commit,tree:$tree}' <<<"$current")"
		;;
	capacity.request)
		next="$(jq -c '.capacity="requested"' <<<"$current")"
		agent_store "$next"
		agent_unlock
		seconds="$(agent_seconds "${OPT[wait]:-0s}")"
		deadline=$((SECONDS + seconds))
		while :; do
			if [[ -f "$CTXDIR/grant.json" ]] && jq -e --arg run "$RUN" '.runID==$run and .granted==true' "$CTXDIR/grant.json" >/dev/null; then
				agent_json "$CTXDIR/grant.json"
				return
			fi
			((SECONDS < deadline)) || agent_fail 'capacity pending; do not start a heavy command'
			agent_wait "$CTXDIR" "$((deadline - SECONDS))"
		done
		;;
	capacity.release) next="$(jq -c '.capacity="released"' <<<"$current")" ;;
	*) agent_fail 'use criteria, start, check, run-check, progress, finish or status; no history/result archive operations' ;;
	esac
	agent_store "$next"
	agent_unlock
	if [[ "$OP" == receive ]]; then jq -c --argjson input "${input:-null}" '{workflow:.workflow,input:($input.note//null)}' "$STATE"; else jq -c .workflow "$STATE"; fi
}

agent_role_view() {
	local dir="$1" runtime='{"processState":"unlaunched","exitCode":null}'
	if [[ -f "$dir/runtime.json" ]]; then runtime="$(agent_runtime "$dir")"; fi
	jq -cn --arg context "$dir/context.json" --argjson current "$(agent_json "$dir/state.json")" --argjson runtime "$runtime" '{contextFile:$context,runID:$current.workflow.runID,workflow:$current.workflow,processState:$runtime.processState,exitCode:$runtime.exitCode}'
}
agent_task_file() { printf '%s/tasks/%s/task.json\n' "$CTXDIR" "$1"; }
# Validate a direct role with its own immutable assignment/template binding.
agent_assigned_current() {
	local CTXDIR="$1" CONTEXT RUN SKILL STATE REPO
	CONTEXT="$(agent_json "$CTXDIR/context.json")"
	REPO="$(jq -er .repo <<<"$CONTEXT")"
	RUN="$(jq -er .runID <<<"$CONTEXT")"
	SKILL="$(jq -er .skill <<<"$CONTEXT")"
	STATE="$CTXDIR/state.json"
	agent_current
}
agent_review_candidate() {
	local dir="$1" spec="$2"
	agent_same_inputs "$spec" "$dir"
	jq -e --argjson task "$spec" '
		.activity=="reviewing" and .base==$task.candidate.commit
		and .specification.candidate==$task.candidate
		and .builderRunID==$task.builder.runID' "$dir/assignment.json" >/dev/null || agent_fail 'review belongs to a different frozen candidate or builder'
}
agent_accepted_reviews() {
	local spec="$1" index="$2" key run dir current skill
	jq -e '. as $task|.candidate!=null and .builder.completed==true and all(.requiredReviews[];$task.reviews[.].met==true and $task.reviews[.].candidate==$task.candidate.commit)' <<<"$spec" >/dev/null || agent_fail 'current independent review criteria not met'
	while IFS= read -r key; do
		run="$(jq -er --arg key "$key" '.reviews[$key].runID' <<<"$spec")" || agent_fail 'review is not bound to a current role'
		dir="$(jq -er --arg run "$run" '.roles[$run]//error("Review role replaced")' "$index")"
		current="$(agent_assigned_current "$dir")" || agent_fail 'invalid current review'
		agent_review_candidate "$dir" "$spec"
		skill="$(jq -r .workflow.skill <<<"$current")"
		[[ "$(jq -er --arg skill "$skill" '.[$skill].reviewKey' "$AGENT_CONTRACT_ROOT/skills.json")" == "$key" ]] || agent_fail 'wrong current review role'
		jq -e --arg run "$run" --arg key "$key" --argjson current "$current" '.reviews[$key].criteria==$current.workflow.criteria and $current.workflow.runID==$run and $current.workflow.state=="completed" and $current.operation==null and all($current.workflow.criteria[];.==true or .=="not-applicable")' <<<"$spec" >/dev/null || agent_fail 'current review no longer meets acceptance'
	done < <(jq -r '.requiredReviews[]' <<<"$spec")
}
agent_coord_current() {
	local index="$CTXDIR/coordination.json" task file spec skill activity key dir run context current candidate scope validations exclusions acceptance views='[]' seconds deadline changed count budget base branch target tree command id code grants=0 value
	current="$(agent_current)"
	case "$OP" in
	check | progress | criteria | paths | block | receive)
		agent_worker_current
		return
		;;
	question)
		OP=block
		agent_worker_current
		return
		;;
	init)
		agent_lock "$CTXDIR"
		if [[ ! -f "$index" ]]; then
			for key in builders reviewers gates cpu memory; do [[ "${OPT[$key]:-1}" =~ ^[1-9][0-9]*$ ]] || agent_fail 'positive resource budget required'; done
			jq -cn --arg builders "${OPT[builders]:-1}" --arg reviewers "${OPT[reviewers]:-2}" --arg gates "${OPT[gates]:-1}" --arg cpu "${OPT[cpu]:-1}" --arg memory "${OPT[memory]:-1}" '{limits:{builders:($builders|tonumber),reviewers:($reviewers|tonumber),gates:($gates|tonumber),cpu:($cpu|tonumber),memoryGiB:($memory|tonumber)},tasks:{},roles:{},observed:{}}' | agent_atomic "$index"
			current="$(agent_current)"
			jq -c '.workflow.state="in-progress"' <<<"$current" | agent_atomic "$STATE"
		fi
		agent_unlock
		jq -c .limits "$index"
		;;
	task.add)
		agent_need task
		task="${OPT[task]}"
		agent_id "$task"
		agent_need skill
		skill="$(agent_skill "${OPT[skill]}")"
		agent_need approval-file
		for scope in "${LANGUAGES[@]}"; do REVIEWS+=("$scope:code" "$scope:test"); done
		for key in "${REVIEWS[@]}"; do jq -e --arg key "$key" 'any(.[];.reviewKey==$key)' "$AGENT_CONTRACT_ROOT/skills.json" >/dev/null || agent_fail 'unknown review scope'; done
		for command in "${GATES[@]}"; do agent_is_task_command "$command" || agent_fail 'integration validations require a root task target'; done
		value="$(agent_validation_pairs command "${VALIDATIONS[@]}")"
		exclusions="$(agent_validation_pairs exclusion "${EXCLUSIONS[@]}")"
		validations="$(agent_task_validations "$skill" "$(agent_array "${REVIEWS[@]}")" "$exclusions" | jq -c --argjson explicit "$value" '.+$explicit')"
		jq -e --argjson exclusions "$exclusions" 'all(keys[];. as $key|$exclusions|has($key)|not)' <<<"$validations" >/dev/null || agent_fail 'command and exclusion cannot share a criterion'
		acceptance="$(agent_task_acceptance)"
		if agent_criteria "$skill" | jq -e 'any(.[];.validation.kind=="review")' >/dev/null || [[ "$acceptance" != '{}' ]]; then
			((${#REVIEWS[@]} > 0)) || agent_fail 'judgment criteria require at least one independent review scope'
		fi
		for scope in "${OWNED[@]}"; do
			[[ "$scope" != /* && "$scope" != *'*'* && ("$scope" == . || "$(realpath -m "$REPO/$scope")" == "$REPO/$scope") ]] || agent_fail 'canonical literal repository-relative ownership required'
		done
		agent_lock "$CTXDIR"
		file="$(agent_task_file "$task")"
		[[ ! -f "$file" ]] || agent_fail 'task already exists'
		for key in "${DEPS[@]}"; do jq -e --arg key "$key" '.tasks|has($key)' "$index" >/dev/null || agent_fail 'prerequisite must already exist'; done
		jq -cn --arg task "$task" --arg skill "$skill" --arg approval "${OPT["approval-file"]}" --arg approvalDigest "$(agent_hash <"${OPT["approval-file"]}")" --arg descriptionDigest "$(agent_hash <"${OPT["description-file"]:-${OPT["approval-file"]}}")" --arg description "${OPT["description-file"]:-${OPT["approval-file"]}}" --argjson owned "$(agent_array "${OWNED[@]}")" --argjson deps "$(agent_array "${DEPS[@]}")" --argjson reviews "$(agent_array "${REVIEWS[@]}" | jq 'unique')" --argjson gates "$(agent_array "${GATES[@]}")" --argjson requirements "$(agent_array "${REQUIREMENTS[@]}")" --argjson resources "$(agent_array "${RESOURCES[@]}")" --argjson validations "$validations" --argjson exclusions "$exclusions" --argjson acceptance "$acceptance" --arg skillCriteriaDigest "$(agent_criteria "$skill" | jq -Sc . | agent_hash)" '{validations:$validations,exclusions:$exclusions,acceptance:$acceptance,skillCriteriaDigest:$skillCriteriaDigest,recordRef:$task,skill:$skill,approvalRef:$approval,approvalDigest:$approvalDigest,descriptionRef:$description,descriptionDigest:$descriptionDigest,ownedPaths:$owned,dependencies:$deps,requiredReviews:$reviews,gates:$gates,requirements:$requirements,resources:$resources,state:"pending",candidate:null,builder:null,reviews:{},integrated:false}' | agent_atomic "$file"
		jq -c --arg task "$task" --arg file "$file" '.tasks[$task]=$file' "$index" | agent_atomic "$index"
		agent_unlock
		agent_json "$file"
		;;
	status | ready)
		while IFS= read -r file; do
			spec="$(agent_json "$file")"
			if [[ "$OP" == ready ]]; then
				[[ "$(jq -r .state <<<"$spec")" == pending ]] || continue
				changed=true
				while IFS= read -r key; do [[ "$(jq -r .state "$(agent_task_file "$key")")" == completed ]] || changed=false; done < <(jq -r '.dependencies[]' <<<"$spec")
				[[ "$changed" == true ]] || continue
			fi
			views="$(jq -c --argjson spec "$spec" '.+[$spec]' <<<"$views")"
		done < <(jq -r '.tasks[]' "$index")
		jq -cn --argjson tasks "$views" '{tasks:$tasks}'
		;;
	inspect)
		if [[ -n "${OPT[task]:-}" ]]; then agent_json "$(agent_task_file "${OPT[task]}")"; else
			agent_need run
			dir="$(jq -er --arg run "${OPT[run]}" '.roles[$run]//error("Not a current run")' "$index")"
			agent_role_view "$dir"
		fi
		;;
	dispatch)
		agent_preflight "${OPT[runner]:-}" "${OPT[model]:-}"
		agent_need task
		task="${OPT[task]}"
		agent_id "$task"
		file="$(agent_task_file "$task")"
		spec="$(agent_json "$file")"
		skill="$(agent_skill "${OPT[skill]:-$(jq -r .skill <<<"$spec")}")"
		activity="$(jq -r --arg skill "$skill" '.[$skill].activity' "$AGENT_CONTRACT_ROOT/skills.json")"
		agent_verify_spec "$spec"
		agent_require_validations "$skill" "$spec"
		agent_lock "$CTXDIR"
		[[ "$(jq -r .state <<<"$spec")" != completed ]] || agent_fail 'task already completed'
		while IFS= read -r key; do [[ "$(jq -r .state "$(agent_task_file "$key")")" == completed && "$(jq -r .integrated "$(agent_task_file "$key")")" == true ]] || agent_fail 'prerequisite is not delivered'; done < <(jq -r '.dependencies[]' <<<"$spec")
		if [[ "$activity" == reviewing ]]; then
			key="$(jq -er --arg skill "$skill" '.[$skill].reviewKey' "$AGENT_CONTRACT_ROOT/skills.json")"
			jq -e --arg key "$key" '.candidate!=null and (.requiredReviews|index($key)!=null)' <<<"$spec" >/dev/null || agent_fail 'current builder completion and required review scope needed'
			dir="$CTXDIR/tasks/$task/reviews/$skill"
			budget=reviewers
		else
			[[ "$skill" == "$(jq -r .skill <<<"$spec")" ]] || agent_fail 'wrong builder skill'
			dir="$CTXDIR/tasks/$task/builder"
			budget=builders
		fi
		count=0
		while IFS= read -r context; do
			[[ -f "$context/runtime.json" ]] || continue
			value="$(agent_runtime "$context")"
			if [[ "$(jq -r .processState <<<"$value")" != exited ]]; then
				if [[ "$activity" == reviewing && "$(jq -r .activity "$context/assignment.json")" == reviewing ]] || [[ "$activity" != reviewing && "$(jq -r .activity "$context/assignment.json")" != reviewing ]]; then count=$((count + 1)); fi
				if [[ "$context" == "$CTXDIR/tasks/$task/"* && "$activity" != reviewing ]]; then agent_fail 'task has a current live/unknown writer or reviewer'; fi
				if [[ "$(jq -r .activity "$context/assignment.json")" != reviewing && "$activity" != reviewing ]]; then
					jq -e --slurpfile other "$context/assignment.json" --argjson spec "$spec" 'all($spec.ownedPaths[] as $a|$other[0].specification.ownedPaths[] as $b|[$a,$b];. as $pair|$pair[0]!="." and $pair[1]!="." and $pair[0]!=$pair[1] and ($pair[0]|startswith($pair[1]+"/")|not) and ($pair[1]|startswith($pair[0]+"/")|not)) and (($spec.resources as $r|[$other[0].specification.resources[] as $other|$r[]|select(.==$other)])|length==0)' <<<'{}' >/dev/null || agent_fail 'ownership/resource collision with live/unknown builder'
				fi
			fi
		done < <(jq -r '.roles[]' "$index")
		((count < $(jq -r --arg budget "$budget" '.limits[$budget]' "$index"))) || agent_fail 'role capacity exhausted'
		if [[ -f "$dir/runtime.json" ]]; then agent_stopped "$dir"; fi
		run="${OPT[run]:-$(agent_uuid)}"
		agent_id "$run"
		jq -e --arg run "$run" '.roles[$run]==null' "$index" >/dev/null || agent_fail 'run already current'
		target="${OPT[worktree]:-$CTXDIR/tasks/$task/source}"
		if [[ "$activity" == reviewing ]]; then target="$(jq -r .candidate.workspace <<<"$spec")"; fi
		if [[ ! -d "$target" ]]; then git -C "$REPO" worktree add --detach "$target" HEAD >/dev/null; fi
		target="$(realpath "$target")"
		[[ -z "$(git -C "$target" status --porcelain --untracked-files=all)" ]] || agent_fail 'assigned source must be clean'
		if [[ "$activity" == reviewing ]]; then [[ "$(git -C "$target" rev-parse HEAD)" == "$(jq -r .candidate.commit <<<"$spec")" ]] || agent_fail 'review source differs from completed builder'; fi
		mkdir -p "$dir"
		agent_fifo "$dir"
		base="$(git -C "$target" rev-parse HEAD)"
		jq -cn --arg root "$ROOT" --arg repo "$target" --arg run "$run" --arg task "$task" --arg skill "$skill" --arg parent "$CTXDIR" --arg criteriaDigest "$(agent_criteria "$skill" | jq -Sc . | agent_hash)" '{root:$root,repo:$repo,runID:$run,role:"skill",skill:$skill,recordRef:$task,parentDir:$parent,criteriaDigest:$criteriaDigest,retention:"current"}' | agent_atomic "$dir/context.json"
		jq -cn --arg task "$task" --arg skill "$skill" --arg activity "$activity" --arg base "$base" --argjson spec "$spec" '{recordRef:$task,skill:$skill,activity:$activity,base:$base,specification:($spec|del(.builder,.reviews))}|if $activity=="reviewing" then .builderRunID=$spec.builder.runID else . end' | agent_atomic "$dir/assignment.json"
		jq -c --arg digest "$(agent_json "$dir/assignment.json" | jq -Sc . | agent_hash)" '.assignmentDigest=$digest' "$dir/context.json" | agent_atomic "$dir/context.json"
		agent_new_workflow "$skill" "$run" "$task" "$dir" | agent_atomic "$dir/state.json"
		if [[ -f "$dir/grant.json" ]]; then jq -cn --arg run "$run" '{runID:$run,granted:false}' | agent_atomic "$dir/grant.json"; fi
		jq -c --arg run "$run" --arg dir "$dir" '.roles|=with_entries(select(.value!=$dir))|.roles[$run]=$dir|.roles as $roles|.observed|=with_entries(select(.key as $key|$roles|has($key)))' "$index" | agent_atomic "$index"
		if [[ "$activity" == reviewing ]]; then
			spec="$(jq -c --arg key "$key" 'del(.reviews[$key])' <<<"$spec")"
		else spec="$(jq -c '.candidate=null|.builder=null|.reviews={}' <<<"$spec")"; fi
		jq -c '.state="in-progress"|.integrated=false' <<<"$spec" | agent_atomic "$file"
		agent_launch "$dir" "${OPT[runner]:-}" "${OPT[model]:-}"
		agent_unlock
		jq -cn --arg run "$run" --arg context "$dir/context.json" '{runID:$run,contextFile:$context}'
		;;
	collect)
		seconds="$(agent_seconds "${OPT[wait]:-0s}")"
		deadline=$((SECONDS + seconds))
		while :; do
			agent_lock "$CTXDIR"
			views='[]'
			grants=0
			while IFS= read -r dir; do
				if [[ -f "$dir/grant.json" ]] && jq -e '.granted==true' "$dir/grant.json" >/dev/null; then
					current="$(agent_json "$dir/state.json")"
					if jq -e '.capacity=="released" or (.workflow.state|IN("completed","failed","cancelled"))' <<<"$current" >/dev/null || agent_runtime "$dir" | jq -e '.processState=="exited"' >/dev/null; then printf '{"granted":false}\n' | agent_atomic "$dir/grant.json"; else grants=$((grants + 1)); fi
				fi
			done < <(jq -r '.roles[]' "$index")
			while IFS= read -r dir; do
				current="$(agent_json "$dir/state.json")"
				run="$(jq -r .workflow.runID <<<"$current")"
				# Only a live, nonterminal requester may acquire a gate. Unknown
				# owners retain existing reservations but cannot get a new grant.
				if jq -e '.capacity=="requested" and (.workflow.state|IN("completed","failed","cancelled")|not)' <<<"$current" >/dev/null &&
					agent_runtime "$dir" | jq -e '.processState=="running"' >/dev/null &&
					((grants < $(jq -r .limits.gates "$index"))); then
					if [[ ! -f "$dir/grant.json" ]] || ! jq -e --arg run "$run" '.runID==$run and .granted==true' "$dir/grant.json" >/dev/null; then
						jq -cn --arg run "$run" --argjson cpu "$(jq '.limits.cpu/.limits.gates|floor' "$index")" '{runID:$run,granted:true,cpu:$cpu}' | agent_atomic "$dir/grant.json"
						grants=$((grants + 1))
						agent_notify "$dir"
					fi
				fi
				value="$(agent_role_view "$dir")"
				id="$(printf '%s' "$value" | agent_hash)"
				if [[ "$id" != "$(jq -r --arg run "$run" '.observed[$run]//empty' "$index")" ]]; then
					views="$(jq -c --argjson value "$value" '.+[$value]' <<<"$views")"
					jq -c --arg run "$run" --arg id "$id" '.observed[$run]=$id' "$index" | agent_atomic "$index"
				fi
			done < <(jq -r '.roles[]' "$index")
			agent_unlock
			[[ "$views" == '[]' && "$SECONDS" -lt "$deadline" ]] || break
			agent_wait "$CTXDIR" "$((deadline - SECONDS))"
		done
		jq -cn --argjson current "$views" '{current:$current}'
		;;
	answer | cancel)
		agent_need run
		agent_need note
		((${#OPT[note]} <= 512)) || agent_fail 'current input must be concise'
		agent_lock "$CTXDIR"
		dir="$(jq -er --arg run "${OPT[run]}" '.roles[$run]//error("Not a current run")' "$index")"
		jq -cn --arg run "${OPT[run]}" --arg id "$(agent_uuid)" --arg kind "$OP" --arg note "${OPT[note]}" '{runID:$run,id:$id,kind:$kind,note:$note}' | agent_atomic "$dir/input.json"
		agent_notify "$dir"
		agent_unlock
		printf '{"currentInput":true}\n'
		;;
	accept)
		agent_need run
		agent_lock "$CTXDIR"
		dir="$(jq -er --arg run "${OPT[run]}" '.roles[$run]' "$index")"
		agent_stopped "$dir"
		current="$(agent_assigned_current "$dir")" || agent_fail 'invalid completed role binding'
		[[ "$(jq -r .workflow.runID <<<"$current")" == "${OPT[run]}" && "$(jq -r .runID "$dir/runtime.json")" == "${OPT[run]}" ]] || agent_fail 'stale completed role identity'
		jq -e '.workflow.state=="completed" and .operation==null' <<<"$current" >/dev/null || agent_fail 'worker has not completed its own checklist'
		task="$(jq -r .workflow.recordRef <<<"$current")"
		file="$(agent_task_file "$task")"
		spec="$(agent_json "$file")"
		skill="$(jq -r .workflow.skill <<<"$current")"
		agent_verify_spec "$spec"
		agent_same_inputs "$spec" "$dir"
		[[ "$(agent_criteria "$skill" | jq -Sc . | agent_hash)" == "$(jq -r .criteriaDigest "$dir/context.json")" ]] || agent_fail 'completed checklist belongs to an outdated template'
		activity="$(jq -r .activity "$dir/assignment.json")"
		target="$(jq -r .repo "$dir/context.json")"
		[[ -z "$(git -C "$target" status --porcelain --untracked-files=all)" ]] || agent_fail 'work product is dirty'
		if [[ "$activity" == reviewing ]]; then
			agent_review_candidate "$dir" "$spec"
			[[ "$(git -C "$target" rev-parse HEAD)" == "$(jq -r .candidate.commit <<<"$spec")" && "$(git -C "$target" rev-parse 'HEAD^{tree}')" == "$(jq -r .candidate.tree <<<"$spec")" ]] || agent_fail 'stale review source'
			key="$(jq -er --arg skill "$skill" '.[$skill].reviewKey' "$AGENT_CONTRACT_ROOT/skills.json")"
			jq -c --arg key "$key" --argjson current "$current" --arg candidate "$(jq -r .candidate.commit <<<"$spec")" '.reviews[$key]={runID:$current.workflow.runID,candidate:$candidate,criteria:$current.workflow.criteria,completed:true,met:all($current.workflow.criteria[];.==true or .=="not-applicable")}' <<<"$spec" | agent_atomic "$file"
		else
			agent_validation_met "$current" "$(agent_criteria "$skill")" false || agent_fail 'builder executable validation not met'
			base="$(jq -r .base "$dir/assignment.json")"
			candidate="$(git -C "$target" rev-parse HEAD)"
			tree="$(git -C "$target" rev-parse 'HEAD^{tree}')"
			while IFS= read -r key; do jq -e --arg path "$key" '.ownedPaths|any(.[];. as $owned|$owned=="." or $owned==$path or ($path|startswith($owned+"/")))' <<<"$spec" >/dev/null || agent_fail 'builder changed unowned source'; done < <(git -C "$target" diff --name-only "$base" "$candidate")
			if ! jq -e --arg run "${OPT[run]}" --arg candidate "$candidate" '.builder.runID==$run and .candidate.commit==$candidate' <<<"$spec" >/dev/null; then
				jq -c --arg run "${OPT[run]}" --arg candidate "$candidate" --arg tree "$tree" --arg workspace "$target" --argjson criteria "$(jq .workflow.criteria <<<"$current")" '.candidate={commit:$candidate,tree:$tree,workspace:$workspace}|.builder={runID:$run,completed:true,criteria:$criteria}|.reviews={}|.integrated=false' <<<"$spec" | agent_atomic "$file"
			fi
		fi
		agent_unlock
		agent_json "$file"
		;;
	integrate)
		agent_need task
		task="${OPT[task]}"
		file="$(agent_task_file "$task")"
		agent_lock "$CTXDIR"
		spec="$(agent_json "$file")"
		agent_accepted_reviews "$spec" "$index"
		while IFS= read -r dir; do [[ "$(jq -r .workflow.recordRef "$dir/state.json")" != "$task" ]] || agent_stopped "$dir"; done < <(jq -r '.roles[]' "$index")
		agent_verify_spec "$spec"
		candidate="$(jq -r .candidate.commit <<<"$spec")"
		target="$(jq -r .candidate.workspace <<<"$spec")"
		[[ "$(git -C "$target" rev-parse HEAD)" == "$candidate" && -z "$(git -C "$target" status --porcelain --untracked-files=all)" ]] || agent_fail 'builder/review source changed'
		base="$(git -C "$REPO" rev-parse HEAD)"
		branch="$(git -C "$REPO" symbolic-ref --short HEAD)"
		[[ -z "$(git -C "$REPO" status --porcelain --untracked-files=all)" ]] || agent_fail 'integration target dirty; preserve/isolate it'
		git -C "$REPO" merge-base --is-ancestor "$base" "$candidate" || agent_fail 'combine divergent source in a builder and review it first'
		while IFS= read -r command; do
			command="$(jq -r . <<<"$command")"
			code=0
			(
				cd "$target"
				agent_run_task "$command"
			) </dev/null >/dev/null 2>&1 || code=$?
			((code == 0)) || agent_fail 'integration acceptance check failed; no command log retained'
			[[ "$(git -C "$target" rev-parse HEAD)" == "$candidate" && -z "$(git -C "$target" status --porcelain --untracked-files=all)" ]] || agent_fail 'acceptance command modified approved source'
		done < <(jq -c '.gates[]' <<<"$spec")
		[[ "$(git -C "$REPO" rev-parse HEAD)" == "$base" && "$(git -C "$REPO" symbolic-ref --short HEAD)" == "$branch" && -z "$(git -C "$REPO" status --porcelain --untracked-files=all)" ]] || agent_fail 'target changed during checks'
		agent_verify_spec "$spec"
		git -C "$REPO" merge --ff-only "$candidate" >/dev/null
		jq -c '.integrated=true' <<<"$spec" | agent_atomic "$file"
		agent_unlock
		agent_json "$file"
		;;
	task.complete)
		agent_need task
		file="$(agent_task_file "${OPT[task]}")"
		agent_lock "$CTXDIR"
		spec="$(agent_json "$file")"
		jq -e '.integrated==true' <<<"$spec" >/dev/null || agent_fail 'integration not complete'
		agent_accepted_reviews "$spec" "$index"
		git -C "$REPO" merge-base --is-ancestor "$(jq -r .candidate.commit <<<"$spec")" HEAD || agent_fail 'accepted source is not delivered'
		jq -c '.state="completed"' <<<"$spec" | agent_atomic "$file"
		agent_unlock
		agent_json "$file"
		;;
	finish)
		agent_lock "$CTXDIR"
		while IFS= read -r file; do jq -e '.state=="completed" and .integrated==true' "$file" >/dev/null || agent_fail 'assigned work incomplete'; done < <(jq -r '.tasks[]' "$index")
		current="$(agent_current)"
		while IFS= read -r id; do
			agent_coord_validation "$id" || agent_fail 'coordinator state validation failed'
			current="$(jq -c --arg id "$id" '.workflow.criteria[$id]=true' <<<"$current")"
		done < <(agent_criteria "$SKILL" | jq -r 'keys[]')
		jq -c '.workflow.state="completed"|.workflow.stage=null' <<<"$current" | agent_atomic "$STATE"
		agent_unlock
		printf '{"state":"completed"}\n' | agent_atomic "$CTXDIR/coordinator-finished.json"
		agent_notify "$ROOT"
		printf '{"state":"completed"}\n'
		;;
	*) agent_fail 'unsupported coordinator operation; use current task/role state and checklists' ;;
	esac
}
agent_main() {
	for tool in jq yq git dirname realpath sha256sum uuidgen tr date mkdir mv mktemp mkfifo dd ps rmdir touch; do command -v "$tool" >/dev/null || {
		printf 'Missing tool: %s\n' "$tool" >&2
		return 1
	}; done
	umask 077
	AGENT_BIN_DIR="${AGENT_BIN_DIR:-$(cd "$(dirname "$0")" && pwd)}"
	export AGENT_BIN_DIR
	agent_parse_current "$@"
	case "$OWNER" in dispatch) agent_dispatch_current ;; coordinate) agent_coord_current ;; work) agent_worker_current ;; esac
}
