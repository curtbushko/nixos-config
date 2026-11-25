{
  config,
  lib,
  inputs,
  ...
}: let
  inherit (lib) mkIf;
  cfg = config.ns.tools;
in {
  imports = [inputs.direnv-instant.homeModules.direnv-instant];

  config = mkIf cfg.enable {
    programs.direnv-instant = {
      enable = true;
      enableZshIntegration = false;
    };
    programs.zsh.initContent = mkIf config.programs.zsh.enable ''
      # Re-sourcing direnv-instant 1.3's hook chains TRAPUSR1 to itself.
      if [[ -z ''${__DIRENV_INSTANT_HOOKED-} ]]; then
        eval "$(direnv-instant hook zsh)"
      fi
    '';
    programs.direnv = {
      enable = true;
      # The guarded async hook above replaces the standard synchronous hook.
      enableZshIntegration = lib.mkForce false;
      nix-direnv.enable = true;
      config = {
        global = {
          warn_timeout = 0;
        };
        whitelist = {
          prefix = [
            "$HOME/workspace/github.com/hashicorp"
            "$HOME/workspace/github.com/mitchellh"
            "$HOME/workspace/github.com/curtbushko"
          ];
          exact = ["$HOME/.envrc"];
        };
      };
    };
  };
}
