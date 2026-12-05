#!/usr/bin/env bash
set -euo pipefail

if [[ " $* " == *' rev-parse --show-toplevel '* ]]; then
	printf 'probe\n' >>"$GIT_TEST_CALLS"
	fault=false
	case "$GIT_TEST_MODE" in
	all) fault=true ;;
	after-task)
		if [[ -e "$GIT_TEST_MARKER" ]]; then fault=true; fi
		;;
	director)
		mapfile -d '' -t parent <"/proc/$PPID/cmdline"
		if [[ " ${parent[*]} " == *' director --context-fd '* ]]; then fault=true; fi
		;;
	observe) ;;
	*) exit 1 ;;
	esac
	if [[ "$fault" == true ]]; then
		(
			sleep 30 &
			s=$!
			printf '%s %s %s' "$$" "$BASHPID" "$s" >"$GIT_TEST_PIDS"
			wait "$s"
		) >/dev/null 2>&1 &
		while [[ ! -s "$GIT_TEST_PIDS" ]]; do sleep .01; done
		exit 0
	fi
fi
exec "$GIT_TEST_REAL" "$@"
