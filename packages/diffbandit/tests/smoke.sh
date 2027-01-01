#!/usr/bin/env bash
set -euo pipefail

package="${1:?DiffBandit package path required}"
for command in mktemp env grep; do
	command -v "$command" >/dev/null || exit 1
done
home="$(mktemp -d)"

# No Cargo installation, user configuration, or ambient Git is needed.
[[ "$(env -i HOME="$home" PATH=/nonexistent "$package/bin/diffbandit" --version)" == 'diffbandit 0.3.0' ]]
[[ "$(env -i HOME="$home" PATH=/nonexistent "$package/bin/git-diffbandit" --version)" == 'diffbandit 0.3.0' ]]
input=$'diff --git a/example.txt b/example.txt\n--- a/example.txt\n+++ b/example.txt\n@@ -1 +1 @@\n-before\n+after'
output="$(printf '%s\n' "$input" |
	env -i HOME="$home" PATH=/nonexistent TERM=dumb \
		"$package/bin/diffbandit" pager --dark --width=80)"
grep -Fq 'example.txt' <<<"$output"
grep -Fq 'before' <<<"$output"
grep -Fq 'after' <<<"$output"
# Verify rendered ANSI colors, not just the presence of a configuration file.
printf '%s\n' '[theme]' 'name = "dark"' '[theme.colors]' \
	'bg = "#010203"' 'bg_alt = "#010203"' 'bg_bar = "#010203"' \
	'fg = "#040506"' >"$home/config.toml"
themed="$(printf '%s\n' "$input" |
	env -i HOME="$home" PATH=/nonexistent TERM=dumb \
		DIFFBANDIT_CONFIG="$home/config.toml" \
		"$package/bin/diffbandit" pager --dark --width=80)"
grep -Fq '48;2;1;2;3' <<<"$themed"
grep -Fq '38;2;4;5;6' <<<"$themed"
[[ -s "$package/include/diffbandit.h" ]]
[[ -s "$package/lib/libdiffbandit_ffi.dylib" || -s "$package/lib/libdiffbandit_ffi.so" ]]
printf 'PASS: DiffBandit version, Git subcommand, themed pager and native library\n'
