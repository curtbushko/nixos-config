# Native build target; platform assertions live in agent-packaging.nix.
{nixpkgs ? (builtins.getFlake ("git+file://" + toString ../../../..)).inputs.nixpkgs.outPath}: let
  pkgs = import nixpkgs {
    config = {};
    overlays = [];
  };
  scripts = import ../../scripts/default.nix {
    inherit pkgs;
    inherit (pkgs) lib;
    config.ns.scripts.enable = true;
  };
  names = ["agent-work" "agent-coordinate" "agent-dispatch" "workflow"];
in
  builtins.listToAttrs (map (package: {
      name = pkgs.lib.getName package;
      value = package;
    })
    (builtins.filter (package: builtins.elem (pkgs.lib.getName package) names) scripts.config.content.home.packages))
