#!/usr/bin/env bash
set -euo pipefail

for command in jq mktemp; do
	command -v "$command" >/dev/null || exit 1
done
package="${1:?terminal-browser package directory required}"
extensions="${2:?extension paths JSON required}"
scratch="$(mktemp -d /tmp/tb-extensions.XXXXXX)"
export HOME="$scratch/home"
export XDG_CONFIG_HOME="$scratch/config"
export XDG_DATA_HOME="$scratch/data"
export XDG_CACHE_HOME="$scratch/cache"
export XDG_STATE_HOME="$scratch/state"
export XDG_RUNTIME_DIR="$scratch/run"
export TERMINAL_BROWSER_APPDATA="$scratch/appdata"
export TERMINAL_BROWSER_NO_TELEMETRY=1
mkdir -p "$HOME" "$XDG_RUNTIME_DIR" "$TERMINAL_BROWSER_APPDATA"

# Exercise the activation commands twice with no signed-in browser or vault.
for round in 1 2; do
	printf 'Extension registration round %s\n' "$round"
	for name in onepassword raindrop bitwarden; do
		archive="$(jq -er --arg name "$name" '.[$name]' <<<"$extensions")"
		"$package/bin/terminal-browser" extensions install "$archive" --yes
	done
	unpacked="$(jq -er '."ublock-origin"' <<<"$extensions")"
	"$package/bin/terminal-browser" extensions load "$unpacked"
done

"$package/bin/terminal-browser" extensions list --json | jq -e '
  length == 4 and
  all(.[]; .enabled == true) and
  any(.[]; .id == "aeblfdkhhhdcdjpifhhbdiojplfjncoa") and
  any(.[]; .id == "ldgfbffkinooeloadekpmfoklnobpien") and
  any(.[]; .id == "nngceckbapebfimnlniiiahkandclblb") and
  any(.[]; .name == "uBlock Origin")
'
printf 'PASS: all four requested extensions register without duplicates\n'
