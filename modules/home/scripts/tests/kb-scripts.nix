# Evaluate the KB script registration without building a host configuration.
let
  module = import ../default.nix {
    config.ns.scripts.enable = true;
    lib = {
      types.bool = {};
      mkOption = value: value;
      mkIf = condition: value:
        if condition
        then value
        else {};
      optionals = condition: values:
        if condition
        then values
        else [];
    };
    pkgs = {
      stdenv.hostPlatform = {
        isLinux = false;
        isDarwin = true;
      };
      writeScriptBin = name: text: {inherit name text;};
      writeShellApplication = args: {inherit (args) name text;};
    };
  };
  packages = module.config.home.packages;
  named = name: builtins.head (builtins.filter (package: package.name == name) packages);
in
  assert builtins.all (package: package.name != "kb-calendar") packages;
  assert (named "kb-daily").text == builtins.readFile ../kb-daily;
  assert (named "kb-note").text == builtins.readFile ../kb-note;
  assert (named "kb-session").text == builtins.readFile ../kb-session; true
