#!/usr/bin/env bash
set -euo pipefail
for tool in nvim jq mktemp; do command -v "$tool" >/dev/null; done
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=modules/home/scripts/kb-calendar
source "$root/kb-calendar"
editor="$(command -v nvim)"
work="$(mktemp -d /tmp/kb-rpc.XXXXXXXX)"
socket="$work/nvim.sock"
kb="$work/kb with 'quotes'"
mkdir -p "$kb/daily" "$work/bin"
cat >"$work/bin/rex" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
[[ "$*" == '-S unix:///test/rex.sock focus -s session:kb block:editor' ]]
MOCK
chmod +x "$work/bin/rex"
export PATH="$work/bin:$PATH"
rex_args=(-S unix:///test/rex.sock)
session=session:kb editor_block=block:editor today=20261123
printf 'Original\n' >"$kb/daily/20261124.md"
printf 'Second\n' >"$kb/daily/20261125.md"
"$editor" --headless -u NONE -i NONE --listen "$socket" >"$work/nvim.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true' EXIT
for ((attempt = 0; attempt < 50; attempt++)); do
	if [[ -S "$socket" ]]; then break; fi
	sleep 0.1
done
[[ -S "$socket" ]]
calendar_open 20261124
"$editor" --server "$socket" --remote-expr "setline(1, 'Unsaved changes')" >/dev/null
calendar_open 20261125
[[ "$("$editor" --server "$socket" --remote-expr 'expand("%:t")')" == 20261125.md ]]
[[ "$("$editor" --server "$socket" --remote-expr "getbufvar(bufnr('#'), '&modified')")" == 1 ]]
grep -qx Original "$kb/daily/20261124.md"
calendar_open 20261124
[[ "$("$editor" --server "$socket" --remote-expr 'getline(1)')" == 'Unsaved changes' ]]
[[ "$("$editor" --server "$socket" --remote-expr 'bufloaded(expand("%:p:h") . "/20261125.md")')" == 1 ]]
printf 'kb-calendar real nvim RPC buffers: passed\n'
