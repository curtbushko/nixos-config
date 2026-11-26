#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
for tool in nix-instantiate zsh direnv; do
	command -v "$tool" >/dev/null || {
		printf '%s is required\n' "$tool" >&2
		exit 1
	}
done
cd "$root"
nix-instantiate --eval --strict modules/home/tools/tests/direnv.nix
# Source the standard hook without exporting an environment or loading a shell.
# Repeated initialization must not install signal handlers or duplicate hooks.
hook="$(direnv hook zsh)"
for previous in absent present; do
	zsh -f -s -- "$hook" "$previous" <<'ZSH'
setopt err_exit
integer previous_calls=0
if [[ "$2" == present ]]; then
  TRAPUSR1() { (( previous_calls += 1 )); }
fi
for attempt in 1 2 3; do
  eval "$1"
done
[[ ${#precmd_functions} == 1 && $precmd_functions[1] == _direnv_hook ]]
[[ ${#chpwd_functions} == 1 && $chpwd_functions[1] == _direnv_hook ]]
[[ ${+functions[__direnv_instant_orig_TRAPUSR1]} == 0 ]]
if [[ "$2" == present ]]; then
  TRAPUSR1
  [[ "$previous_calls" == 1 ]]
else
  [[ ${+functions[TRAPUSR1]} == 0 ]]
fi
ZSH
done
printf 'Standard direnv repeated Zsh initialization: passed\n'
