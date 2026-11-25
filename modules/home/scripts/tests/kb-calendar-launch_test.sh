#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
work="$(mktemp -d)"
mkdir -p "$work/bin"
export CAL_LOG="$work/calls" HOME="$work/home" REX_SERVER=https://remote.example REX_SESSION=session:unrelated
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ -z "${REX_SERVER:-}" ]]
jq -cn --args '$ARGS.positional' -- "$@" >>"$CAL_LOG"
if [[ "$*" == 'whoami --json' ]]; then
	printf '%s\n' '{"principal":{"transport":"unix"},"endpoint":"unix:///test/rex.sock"}'
	exit
fi
[[ "$1" == -S && "$2" == unix:///test/rex.sock ]]
shift 2
case "$1" in
ls) printf '%s\n' '{"sessions":[{"label":"kb","session_id":"session:kb"}]}' ;;
window)
	case "$2" in
	ls) printf '%s\n' "$CAL_WINDOWS" ;;
	new) printf '%s\n' '{"window_id":"window:calendar","block_ids":["block:editor"]}' ;;
	*) exit 9 ;;
	esac
	;;
split) printf '%s\n' '{"block_ids":["block:calendar"]}' ;;
block)
	[[ "$*" == 'block call -s session:kb -b block:calendar size' || "$*" == 'block call -s session:kb -b block:editor size' ]]
	printf '%s\n' '{"columns":29,"owner":"client:test"}'
	;;
do) [[ "$*" == 'do session.select session_id=session:kb window_id=window:calendar --json' ]] ;;
*) exit 9 ;;
esac
MOCK
cat >"$work/bin/kb-session" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf '["kb-session"]\n' >>"$CAL_LOG"
MOCK
printf '#!/usr/bin/env bash\nexit 97\n' >"$work/bin/kb-daily"
printf '#!/usr/bin/env bash\nexit 97\n' >"$work/bin/nvim"
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH"
export CAL_WINDOWS='{"windows":[{"label":"calendar-other","window_id":"window:other"}]}'
bash "$root/kb-calendar"
jq -se --arg editor "$work/bin/nvim" --arg path "PATH=$PATH" '
	map(select(.[2:4] != ["window","ls"] and .[2:4] != ["block","call"])) as $calls |
	.[3] == ["-S","unix:///test/rex.sock","window","ls","-s","session:kb","--json"] and
	($calls | .[1] == ["kb-session"] and
	(.[3][2:8] == ["window","new","-s","session:kb","calendar","-c"]) and
	(.[3] | index($editor)) != null and
	(.[3] | index($path)) != null and
	(.[3] | index("--listen")) != null and
	(.[3][-2:] == ["--cmd","set hidden"]) and
	(.[4][2:14] == ["split","-s","session:kb","-b","block:editor","--split=left","--ratio","25","--label","Calendar","--shell=none","--json"]) and
	(.[4] | index($path)) != null and
	(.[4][-7:-5] == ["--pane", (.[3][(.[3] | index("--listen")) + 1])]) and
	(.[4][-5:] == ["session:kb","window:calendar","block:editor","unix:///test/rex.sock",$editor]) and
	.[-1] == ["-S","unix:///test/rex.sock","do","session.select","session_id=session:kb","window_id=window:calendar","--json"])
' "$CAL_LOG" >/dev/null
# Repeated launches only select the existing tab; never mutate either pane.
export CAL_WINDOWS='{"windows":[{"label":"calendar","window_id":"window:calendar","block_ids":["block:calendar","block:editor"]}]}'
for _ in 1 2; do
	: >"$CAL_LOG"
	bash "$root/kb-calendar"
	jq -se '
		. == [
			["whoami","--json"], ["kb-session"],
			["-S","unix:///test/rex.sock","ls","--json"],
			["-S","unix:///test/rex.sock","window","ls","-s","session:kb","--json"],
			["-S","unix:///test/rex.sock","do","session.select","session_id=session:kb","window_id=window:calendar","--json"]
		]
	' "$CAL_LOG" >/dev/null
done
# Ambiguous or invalid inventory must not create anything as a fallback.
for windows in \
	'{"windows":[{"label":"calendar","window_id":"window:one"},{"label":"calendar","window_id":"window:two"}]}' \
	'{"windows":[{"label":"calendar","window_id":""}]}' \
	'{"windows":{}}' \
	'invalid json'; do
	: >"$CAL_LOG"
	if CAL_WINDOWS="$windows" bash "$root/kb-calendar" >"$work/output" 2>&1; then exit 1; fi
	jq -se 'all(.[]; .[2] != "split" and .[2] != "do" and .[2:4] != ["window","new"])' "$CAL_LOG" >/dev/null
done
printf 'kb-calendar layout launcher: passed\n'
