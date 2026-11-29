# Native build target; platform assertions live in agent-packaging.nix.
{nixpkgs ? (builtins.getFlake ("git+file://" + toString ../../../..)).inputs.nixpkgs.outPath}: let
  pkgs = import nixpkgs {};
  scripts = import ../../scripts/default.nix {
    inherit pkgs;
    inherit (pkgs) lib;
    config.ns.scripts.enable = true;
  };
  names = ["agent-work" "agent-coordinate" "agent-dispatch"];
in
  builtins.listToAttrs (map (package: {
      name = package.name;
      value = package;
    })
    (builtins.filter (package: builtins.elem package.name names) scripts.config.content.home.packages))
