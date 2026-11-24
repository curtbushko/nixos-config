{
  lib,
  binPath,
  profileBin,
  logDir,
}: ''
  set -euo pipefail
  case "''${1:-}" in
  kb-calendar | kb-daily | kb-note | kb-session) script="$1" ;;
  *)
  	printf 'rex-whichkey: unsupported KB script\n' >&2
  	exit 1
  	;;
  esac
  shift
  export PATH=${lib.escapeShellArg binPath}
  umask 077
  log_dir=${lib.escapeShellArg logDir}
  mkdir -p "$log_dir"
  exec ${lib.escapeShellArg profileBin}/"$script" "$@" >>"$log_dir/$script.log" 2>&1
''
