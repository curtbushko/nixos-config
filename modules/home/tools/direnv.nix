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
    programs.direnv-instant.enable = true;
    programs.direnv = {
      enable = true;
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
