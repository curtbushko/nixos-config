#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=modules/home/scripts/kb-calendar
source "$root/kb-calendar"
work="$(mktemp -d)"
# Monday-first grid, including leap years and six-week months.
calendar_month 2026 11
[[ "$offset" == 6 && "$days" == 30 ]]
[[ "$(calendar_hit 25 4)" == 1 ]]
[[ "$(calendar_hit 1 4)" == '' ]]
[[ "$(calendar_hit 1 5)" == 2 ]]
[[ "$(calendar_hit 5 8)" == 24 ]]
[[ "$(calendar_hit 0 5)" == '' && "$(calendar_hit 29 5)" == '' ]]
[[ "$(calendar_hit 5 3)" == '' && "$(calendar_hit 5 10)" == '' ]]
calendar_month 2024 2
[[ "$days" == 29 && "$offset" == 3 ]]
calendar_month 2100 2
[[ "$days" == 28 ]]
calendar_month 2000 2
[[ "$days" == 29 ]]
calendar_month 2026 8
[[ "$offset" == 5 && "$(calendar_hit 1 9)" == 31 ]]

mkdir -p "$work/bin"
export CAL_LOG="$work/calls" HOME="$work/home with 'quotes'"
kb="$HOME/workspace/github.com/curtbushko/kb"
mkdir -p "$kb/daily"
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- "$@" >>"$CAL_LOG"
if [[ "$*" == *'do ui_pick'* ]]; then
	printf '%s\n' "$CAL_REPLY"
fi
MOCK
cat >"$work/bin/kb-daily" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- kb-daily "$@" >>"$CAL_LOG"
[[ "${CAL_FAIL:-}" != ensure ]] || exit 9
[[ "$1" == --ensure ]]
name="${2:-20261123}"
printf 'New note\n' >"$HOME/workspace/github.com/curtbushko/kb/daily/$name.md"
MOCK
cat >"$work/bin/nvim" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
jq -cn --args '$ARGS.positional' -- nvim "$@" >>"$CAL_LOG"
[[ "${CAL_FAIL:-}" != editor ]]
MOCK
chmod +x "$work/bin/"*
export PATH="$work/bin:$PATH"
rex_args=(-S unix:///test/rex.sock)
editor="$work/bin/nvim"
socket="$work/editor.sock"
session=session:kb
window=window:calendar
editor_block=block:editor
today=20261123
# Colors distinguish note state without changing cell widths or mouse targets.
calendar_month 2026 11
month_name=November selected=24 status='Click a day to open its note.'
printf 'Existing\n' >"$kb/daily/20261119.md"
printf 'Existing\n' >"$kb/daily/20261102.md"
rendered="$(calendar_draw)"
[[ "$rendered" == *$'\033[32m 19 '* ]]
[[ "$rendered" == *$'\033[32m 02 '* ]]
[[ "$rendered" == *$'\033[90m 01 '* ]]
[[ "$rendered" != *'. note'* ]]
[[ "$rendered" != *'[today]'* && "$rendered" != *'no note'* ]]
[[ "$rendered" == *$' \033[7m\033[90m24\033[0m'* ]]
[[ "$rendered" != *$'\033[7m\033[90m 24'* ]]
[[ "$rendered" == *$'\033[1;35m['* ]]
[[ "$rendered" == *$'\033[90m23'* ]]
printf 'Existing\n' >"$kb/daily/20261123.md"
rendered="$(calendar_draw)"
[[ "$rendered" == *$'\033[32m23'* ]]
[[ "$rendered" != *$'\033[4m'* ]]
[[ "$rendered" == *$'\033[90mh/j/k/l move; Enter opens\nt today; q close calendar\033[0m'* ]]
[[ "$rendered" == *$'\033[90mClick a day to open its note'* ]]
# Strip ANSI control sequences and keep every visible line within the pane width.
printf '%s\n' "$rendered" | awk '{gsub(/\033\[[0-9;?]*[[:alpha:]]/, ""); if (length > 28 || (NR >= 4 && NR <= 9 && /\./)) exit 1}'
: >"$CAL_LOG"
calendar_open 20261123
jq -se '.[0] == ["kb-daily","--ensure"] and any(.[]; .[0] == "nvim") and .[-1][-1] == "block:editor"' "$CAL_LOG" >/dev/null
: >"$CAL_LOG"
calendar_open 20261123
jq -se 'all(.[]; .[2] != "ui_pick")' "$CAL_LOG" >/dev/null
: >"$CAL_LOG"
export CAL_REPLY='{"reason":"cancelled"}'
if calendar_open 20261124; then exit 1; else [[ $? == 2 ]]; fi
[[ ! -e "$kb/daily/20261124.md" ]]
jq -se 'length == 1 and .[0][3] == "ui_pick"' "$CAL_LOG" >/dev/null
: >"$CAL_LOG"
export CAL_REPLY='{"value":"create"}'
calendar_open 20261124
[[ -f "$kb/daily/20261124.md" ]]
jq -se '.[1] == ["kb-daily","--ensure","20261124"] and any(.[]; .[0] == "nvim")' "$CAL_LOG" >/dev/null
: >"$CAL_LOG"
printf 'Keep existing\n' >"$kb/daily/20261125.md"
calendar_open 20261125
grep -qx 'Keep existing' "$kb/daily/20261125.md"
jq -se 'all(.[]; .[0] != "kb-daily" and .[3] != "ui_pick")' "$CAL_LOG" >/dev/null
: >"$CAL_LOG"
export CAL_FAIL=ensure
if calendar_open 20261126; then exit 1; fi
jq -se 'all(.[]; .[0] != "nvim")' "$CAL_LOG" >/dev/null
export CAL_FAIL=editor
if calendar_open 20261125; then exit 1; fi
unset CAL_FAIL
: >"$CAL_LOG"
export CAL_REPLY='{"reason":"unsupported"}'
if calendar_open 20261127; then exit 1; fi
[[ ! -f "$kb/daily/20261127.md" ]]
if calendar_open '../../bad'; then exit 1; fi
# Exercise actual SGR mouse input and terminal teardown through a pseudo-terminal.
command -v expect >/dev/null
printf '#!/usr/bin/env bash\nexit 0\n' >"$work/bin/kb-session"
cat >"$work/bin/date" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$1" in
+%Y%m%d) printf '20261123\n' ;;
+%B) printf 'November\n' ;;
*) exit 9 ;;
esac
MOCK
chmod +x "$work/bin/"*
export CAL_SCRIPT="$root/kb-calendar" CAL_EDITOR="$editor" CAL_SOCKET="$socket"
expect <<'EXPECT'
set timeout 5
log_user 0
spawn -noecho sh -c {stty rows 24 cols 80; exec bash "$CAL_SCRIPT" --pane "$CAL_SOCKET" session:kb window:calendar block:editor unix:///test/rex.sock "$CAL_EDITOR"}
expect {
    "Click a day" {}
    timeout {exit 1}
}
send -- "\033\[<0;5;8M"
expect {
    "Opened 20261124" {}
    timeout {exit 1}
}
send -- "q"
expect eof
set result [wait]
if {[lindex $result 3] != 0} {puts stderr $expect_out(buffer); exit 1}
EXPECT
printf 'kb-calendar tests passed\n'
