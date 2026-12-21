let
  module = import ../../omniwm.nix {
    config = {
      ns.wm.omniwm.enable = true;
      ns.wm.rectangle.enable = false;
      home.homeDirectory = "/test";
    };
    lib = {
      mkEnableOption = _: {};
      mkIf = _: value: value;
      hm.dag.entryAfter = _: value: value;
    };
    pkgs = {
      writeScriptBin = _: _: "/permission-check";
      writeText = _: _: "/skhdrc";
      skhd = "/skhd";
      bash = "/bash";
      stdenv.hostPlatform.isDarwin = true;
      formats.toml = _: {generate = _: _: "/settings.toml";};
    };
  };
  files = module.config.xdg.configFile;
  source = builtins.readFile files."omniwm/settings.luau".source;
in
  assert !(files ? "omniwm/settings.toml");
  assert files."omniwm/settings.luau".force;
  assert builtins.match ".*workspaceBar = [{][[:space:]]*enabled = false;?.*" source != null;
  assert builtins.match ".*hotkeysEnabled = false.*" source != null;
  assert builtins.match ".*defaultContainerPrimarySpan = 1.*" source != null;
  assert builtins.match ".*return settings.*" source != null; true
