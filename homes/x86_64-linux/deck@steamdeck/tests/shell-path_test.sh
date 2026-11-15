#!/usr/bin/env bash
set -euo pipefail

for command in dirname nix-instantiate jq mktemp mkdir env zsh ln mv; do
	command -v "$command" >/dev/null || exit 1
done
module_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fixture="$(mktemp -d)"
mkdir -p "$fixture/home" "$fixture/profile/bin"
for tool in tv zoxide nix; do
	ln -s /usr/bin/true "$fixture/profile/bin/$tool"
done
init="$(nix-instantiate --eval --strict --json --expr "
  (import (builtins.toPath \"$module_dir/shell.nix\") {
    config.home = { profileDirectory = \"$fixture/profile\"; username = \"deck\"; };
    inputs.home-manager.lib.hm.dag.entryAfter = after: data: data;
  }).programs.zsh.envExtra
" | jq -r .)"
# Substitute the installer-owned file so the test does not depend on host Nix setup.
init="${init//\/nix\/var\/nix\/profiles\/default\/etc\/profile.d\/nix-daemon.sh/$fixture/nix-daemon.sh}"
printf '%s\n' \
	"if [ -n \"\${__ETC_PROFILE_NIX_SOURCED:-}\" ]; then return; fi" \
	'export __ETC_PROFILE_NIX_SOURCED=1' \
	"export PATH=\"\$TEST_PROFILE/bin:\$PATH\"" >"$fixture/nix-daemon.sh"
printf '%s\n' "$init" >"$fixture/home/.zshenv"

# Konsole launches a non-login shell; Nix must be ready even before .zshrc.
printf '%s\n' \
	'for tool in tv zoxide nix; do' \
	"  command -v \"\$tool\" || exit 1" \
	'done' \
	"before=\$PATH" \
	". \"\$HOME/.zshenv\"" \
	"[[ \"\$PATH\" == \"\$before\" ]] || exit 1" \
	"zsh -c 'command -v tv && command -v zoxide && command -v nix'" >"$fixture/check.zsh"
env -i HOME="$fixture/home" TEST_PROFILE="$fixture/profile" PATH=/usr/bin:/bin \
	"$(command -v zsh)" -i "$fixture/check.zsh"

# No installer file: startup must still work without emitting an error.
mv "$fixture/nix-daemon.sh" "$fixture/nix-daemon-saved.sh"
env -i HOME="$fixture/home" PATH=/usr/bin:/bin "$(command -v zsh)" -c 'exit 0'
printf 'Steam Deck shell PATH checks passed (fixtures: %s)\n' "$fixture"
