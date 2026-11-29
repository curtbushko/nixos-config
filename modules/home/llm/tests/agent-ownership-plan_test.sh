#!/usr/bin/env bash
set -euo pipefail
for tool in awk grep dirname; do command -v "$tool" >/dev/null || exit 1; done
repo="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
plan="${1:-$repo/docs/agent-ownership-plan.md}"
tasks="${2:-$repo/docs/agent-ownership-tasks.tsv}"
[[ -r "$plan" && -r "$tasks" ]] || {
	printf 'Plan and task graph must both exist\n' >&2
	exit 1
}
awk -F '\t' '
function reject(message) { print "Plan graph: " message > "/dev/stderr"; bad=1 }
NR==1 {
  if ($0!="task_id\tphase\tarea\tprerequisites\trequirements\tdeliverable\tverification") reject("unexpected header")
  next
}
{
  if (NF!=7) { reject("expected seven columns at line " NR); next }
  if ($1!~/^T[0-9][0-9]$/ || seen[$1]++) reject("invalid/duplicate task " $1)
  if ($2!~/^P[0-9]+$/) reject("invalid phase for " $1)
  if ($3!~/^(shared|dispatcher|coordinator|skill)$/) reject("invalid ownership area for " $1)
  for (i=1;i<=NF;i++) if ($i=="") reject("empty field for " $1)
  ids[$1]=1; dependencies[$1]=$4
  n=split($5,req,",")
  for (i=1;i<=n;i++) {
    if (req[i]!~/^R(0[1-9]|1[0-4])$/) reject("unknown requirement " req[i])
    coverage[req[i]]=1
  }
  if ($7!~/^V[0-9][0-9]$/) reject("invalid verification for " $1)
  count++
}
END {
  if (count!=17) reject("expected 17 proposed implementation tasks")
  for (id in ids) {
    if (dependencies[id]=="-") continue
    n=split(dependencies[id],dep,",")
    delete localDeps
    for (i=1;i<=n;i++) {
      if (!(dep[i] in ids)) reject("unknown prerequisite " dep[i] " on " id)
      if (dep[i]==id || localDeps[dep[i]]++) reject("self/duplicate prerequisite on " id)
    }
  }
  for (i=1;i<=14;i++) if (!(sprintf("R%02d",i) in coverage)) reject("missing requirement coverage R" sprintf("%02d",i))
  if (bad) exit 1
  do {
    progress=0
    for (id in ids) {
      if (done[id]) continue
      eligible=1
      if (dependencies[id]!="-") {
        n=split(dependencies[id],dep,",")
        for (i=1;i<=n;i++) if (!done[dep[i]]) eligible=0
      }
      if (eligible) { done[id]=1; processed++; progress=1 }
    }
  } while (progress)
  if (processed!=count) { reject("dependency cycle"); exit 1 }
}' "$tasks"
while IFS=$'\t' read -r id _ _ _ _ _ verification; do
	[[ "$id" != task_id ]] || continue
	[[ "$(grep -c "^### $id " "$plan")" == 1 ]] || {
		printf 'Missing/duplicate task description: %s\n' "$id" >&2
		exit 1
	}
	grep -q "^### $verification " "$plan" || {
		printf 'Missing verification scenario: %s\n' "$verification" >&2
		exit 1
	}
done <"$tasks"
for number in {1..14}; do
	printf -v requirement 'R%02d' "$number"
	grep -Fq "| $requirement |" "$plan"
done
normalized="$(awk '{for(i=1;i<=NF;i++) printf "%s ", $i}' "$plan")"
if grep -Eq '\.tasks/' <<<"$normalized"; then
	printf 'Plan still requires retired task tooling or its storage layout\n' >&2
	exit 1
fi
for policy in 'No schema versions' 'No dependency on the retired task tool' 'Dispatcher -> Coordinator -> Skill agents' 'Communication transport remains undecided' 'not a live task collection'; do
	grep -Fq "$policy" <<<"$normalized" || {
		printf 'Missing plan constraint: %s\n' "$policy" >&2
		exit 1
	}
done
while IFS= read -r link; do
	link="${link#](}"
	link="${link%%#*}"
	[[ -z "$link" || "$link" == *://* ]] && continue
	[[ -f "$(dirname "$plan")/$link" ]] || {
		printf 'Broken plan reference: %s\n' "$link" >&2
		exit 1
	}
done < <(grep -oE '\]\([^)]+' "$plan" || true)
if [[ "${3:-}" != --fixture ]]; then
	expect_rejection() {
		local scenario="$1" expected="$2" candidate="$3" output
		if output="$("$BASH" "${BASH_SOURCE[0]}" "$plan" "$candidate" --fixture 2>&1)"; then
			printf 'Invalid fixture accepted: %s\n' "$scenario" >&2
			exit 1
		fi
		grep -Fq "$expected" <<<"$output" || {
			printf 'Wrong failure for %s: %s\n' "$scenario" "$output" >&2
			exit 1
		}
		printf 'Rejected invalid fixture: %s\n' "$scenario"
	}
	expect_rejection duplicate 'invalid/duplicate task' <(awk 'BEGIN{FS=OFS="\t"} NR==3{$1="T01"} {print}' "$tasks")
	expect_rejection cycle 'dependency cycle' <(awk 'BEGIN{FS=OFS="\t"} NR==2{$4="T17"} {print}' "$tasks")
	expect_rejection unknown-prerequisite 'unknown prerequisite' <(awk 'BEGIN{FS=OFS="\t"} NR==2{$4="T99"} {print}' "$tasks")
	expect_rejection missing-coverage 'missing requirement coverage R14' <(awk 'BEGIN{FS=OFS="\t"} NR>1{gsub(/,R14/,"",$5)} {print}' "$tasks")
fi
printf 'Plan verified: 17 tasks, acyclic dependencies, 14 requirements covered, verification scenarios linked.\n'
