#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
for tool in nix-instantiate jq zsh direnv-instant; do
	command -v "$tool" >/dev/null || {
		printf '%s is required\n' "$tool" >&2
		exit 1
	}
done
work="$(mktemp -d)"
mkdir -p "$work/bin"
# Exercise the real upstream hook, but never start a daemon or load a dev shell.
direnv-instant hook zsh >"$work/upstream.zsh"
export DIRENV_TEST_WORK="$work"
cat >"$work/bin/direnv-instant" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$1" in
hook)
	printf 'hook\n' >>"$DIRENV_TEST_WORK/calls"
	printf '%s\n' "$(<"$DIRENV_TEST_WORK/upstream.zsh")"
	;;
start | stop) : ;;
*) exit 9 ;;
esac
MOCK
chmod +x "$work/bin/direnv-instant"
cd "$root"
nix-instantiate --eval --strict --json --expr '
  let module = import ./modules/home/tools/direnv.nix {
    config = { ns.tools.enable = true; programs.zsh.enable = true; };
    inputs.direnv-instant.homeModules.direnv-instant = {};
    lib = {
      mkIf = condition: content: if condition then content else {};
      mkForce = value: value;
    };
  }; in module.config.programs.zsh.initContent
' | jq -r . >"$work/init.zsh"
for previous in absent present; do
	: >"$work/calls"
	PATH="$work/bin:$PATH" zsh -f -s -- "$work/init.zsh" "$previous" <<'ZSH'
setopt err_exit
FUNCNEST=40
init="$1"
integer previous_calls=0
if [[ "$2" == present ]]; then
  TRAPUSR1() { (( previous_calls += 1 )); }
fi
# Redrawing is irrelevant outside an interactive ZLE session.
zle() { return 0; }
source "$init"
__DIRENV_INSTANT_ENV_FILE=preserved-cache
__DIRENV_INSTANT_STDERR_FILE=preserved-stderr
source "$init"
source "$init"
[[ "$__DIRENV_INSTANT_ENV_FILE" == preserved-cache ]]
[[ "$__DIRENV_INSTANT_STDERR_FILE" == preserved-stderr ]]
[[ ${#precmd_functions[(R)_direnv_hook]} -gt 0 ]]
[[ ${#chpwd_functions[(R)_direnv_hook]} -gt 0 ]]
[[ ${#zshexit_functions[(R)_direnv_exit_cleanup]} -gt 0 ]]
TRAPUSR1
if [[ "$2" == present ]]; then
  [[ "$previous_calls" == 1 ]]
else
  [[ "$previous_calls" == 0 && ${+functions[__direnv_instant_orig_TRAPUSR1]} == 0 ]]
fi
ZSH
	[[ "$(<"$work/calls")" == hook ]]
done
printf 'direnv-instant repeated Zsh initialization: passed\n'
