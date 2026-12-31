#!/usr/bin/env bash
set -euo pipefail

for command in jq mktemp; do
	command -v "$command" >/dev/null || exit 1
done
package="${1:?terminal-browser package directory required}"
extension="${2:?Dark Reader directory required}"
original_home="$HOME"
scratch="$(mktemp -d /tmp/tb-darkreader.XXXXXX)"
export HOME="$scratch/home"
export XDG_CONFIG_HOME="$scratch/config"
export XDG_DATA_HOME="$scratch/data"
export XDG_CACHE_HOME="$scratch/cache"
export XDG_STATE_HOME="$scratch/state"
export XDG_RUNTIME_DIR="$scratch/run"
export TERMINAL_BROWSER_APPDATA="$scratch/appdata"
export TERMINAL_BROWSER_NO_TELEMETRY=1
mkdir -p "$HOME" "$XDG_RUNTIME_DIR" "$TERMINAL_BROWSER_APPDATA"

# Repeated Home Manager activations must not create duplicate extensions.
"$package/bin/terminal-browser" extensions load "$extension"
"$package/bin/terminal-browser" extensions load "$extension"
"$package/bin/terminal-browser" extensions list --json |
	jq -e '[.[] | select(.name == "Dark Reader" and .enabled == true)] | length == 1'

case "$(uname -s)" in
Darwin) electron="$package/lib/terminal-browser/electron/terminal-browser.app/Contents/MacOS/terminal-browser" ;;
Linux) electron="$package/lib/terminal-browser/electron/pixel" ;;
*)
	printf 'Unsupported rendering test platform\n' >&2
	exit 1
	;;
esac
# The fixture uses its own profile and loopback-only page, not the user's tabs.
HOME="$original_home" env -u ELECTRON_RUN_AS_NODE "$electron" \
	"$(dirname "${BASH_SOURCE[0]}")/darkreader.cjs" "$extension" "$scratch/render-profile"
