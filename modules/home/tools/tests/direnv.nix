let
  moduleFor = enable:
    import ../direnv.nix {
      config = {
        ns.tools = {inherit enable;};
        programs.zsh.enable = true;
      };
      inputs.direnv-instant.homeModules.direnv-instant = "direnv-instant-home-module";
      lib = {
        mkIf = condition: content:
          if condition
          then content
          else {};
        mkForce = value: value;
      };
    };
  enabled = moduleFor true;
in
  assert enabled.imports == ["direnv-instant-home-module"];
  assert enabled.config.programs.direnv-instant.enable;
  assert !enabled.config.programs.direnv-instant.enableZshIntegration;
  assert !enabled.config.programs.direnv.enableZshIntegration;
  assert builtins.isString enabled.config.programs.zsh.initContent;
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
