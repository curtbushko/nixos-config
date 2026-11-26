let
  moduleFor = enable:
    import ../direnv.nix {
      config = {
        ns.tools = {inherit enable;};
        programs.zsh.enable = true;
      };
      lib = {
        mkIf = condition: content:
          if condition
          then content
          else {};
      };
    };
  enabled = moduleFor true;
in
  assert !(enabled ? imports);
  assert !(enabled.config.programs ? direnv-instant);
  assert !(enabled.config.programs ? zsh);
  assert enabled.config.programs.direnv.enableZshIntegration;
  assert enabled.config.programs.direnv.enable;
  assert enabled.config.programs.direnv.nix-direnv.enable;
  assert enabled.config.programs.direnv.config.global.warn_timeout == 0;
  assert enabled.config.programs.direnv.config.whitelist
  == {
    prefix = [
      "$HOME/workspace/github.com/hashicorp"
      "$HOME/workspace/github.com/mitchellh"
      "$HOME/workspace/github.com/curtbushko"
    ];
    exact = ["$HOME/.envrc"];
  };
  assert (moduleFor false).config == {}; true
