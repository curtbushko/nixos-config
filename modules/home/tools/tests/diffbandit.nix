# Run with nix eval --impure --json --file modules/home/tools/tests/diffbandit.nix
let
  root = ../../../..;
  flake = builtins.getFlake "git+file://${toString root}";
  inherit (flake.inputs.nixpkgs) lib;
  colors = {
    base00 = "#1d2021";
    base01 = "#282828";
    base02 = "#3c3836";
    base03 = "#504945";
    base04 = "#bdae93";
    base05 = "#d4be98";
    base06 = "#ebdbb2";
    base07 = "#fbf1c7";
    base08 = "#ea6962";
    base09 = "#e78a4e";
    base0A = "#d8a657";
    base0B = "#a9b665";
    base0C = "#89b482";
    base0D = "#7daea3";
    base0E = "#d3869b";
    base0F = "#bd6f3e";
  };
  matchesTint = percent: accent: actual:
    builtins.all (offset: let
      channel = color: lib.fromHexString (builtins.substring offset 2 color);
      ideal = channel colors.base00 * (100 - percent) + channel accent * percent;
      roundingError = channel actual * 100 - ideal;
    in
      roundingError >= -49 && roundingError <= 50) [1 3 5];
  check = system: let
    pkgs = flake.inputs.nixpkgs.legacyPackages.${system}.extend (_: prev: {
      ns = {
        leaf = prev.callPackage (root + "/packages/leaf") {inputs = flake.inputs;};
        terminal-browser = prev.callPackage (root + "/packages/terminal-browser") {};
        diffbandit = prev.callPackage (root + "/packages/diffbandit") {};
      };
    });
    tools = {config, ...}:
      builtins.removeAttrs (import ../default.nix {
        inherit config lib pkgs;
        inputs = flake.inputs;
      }) ["imports"];
    evaluate = enable: palette:
      (lib.evalModules {
        modules = [
          tools
          ../diffbandit.nix
          {
            options.home.packages = lib.mkOption {
              type = lib.types.listOf lib.types.package;
              default = [];
            };
            options.home.extraBuilderCommands = lib.mkOption {
              type = lib.types.lines;
              default = "";
            };
            options.home.activation = lib.mkOption {
              type = lib.types.attrsOf lib.types.anything;
              default = {};
            };
            options.home.shellAliases = lib.mkOption {
              type = lib.types.attrsOf lib.types.str;
              default = {};
            };
            options.lib = lib.mkOption {type = lib.types.attrs;};
            options.xdg.configFile = lib.mkOption {
              type = lib.types.attrsOf lib.types.anything;
              default = {};
            };
            config.lib.stylix.colors.withHashtag = palette;
            options.programs.worktrunk.package = lib.mkOption {type = lib.types.package;};
            config.ns.tools.enable = enable;
          }
        ];
      }).config;
    package = pkgs.ns.diffbandit;
    enabled = evaluate true colors;
    off = evaluate false colors;
    themed = builtins.fromTOML enabled.xdg.configFile."diffbandit/config.toml".text;
    changed =
      builtins.fromTOML
      (evaluate true (colors
        // {
          base00 = "#123456";
          base0B = "#654321";
        })).xdg.configFile."diffbandit/config.toml".text;
  in
    assert builtins.elem package enabled.home.packages;
    assert enabled.home.shellAliases.db == "diffbandit";
    assert off.home.packages == [];
    assert !(off.home.shellAliases ? db);
    assert off.xdg.configFile == {};
    assert themed.theme.colors.bg == colors.base00;
    assert themed.theme.colors.fg == colors.base05;
    assert themed.theme.colors.ok == colors.base0B;
    assert themed.theme.colors.error == colors.base08;
    assert themed.theme.syntax.keyword == colors.base0E;
    assert matchesTint 22 colors.base0B themed.theme.ribbons.add;
    assert matchesTint 22 colors.base08 themed.theme.ribbons.delete;
    assert matchesTint 22 colors.base0D themed.theme.ribbons.change;
    assert matchesTint 40 colors.base0B themed.theme.colors.emph_add;
    assert matchesTint 40 colors.base08 themed.theme.colors.emph_delete;
    assert matchesTint 40 colors.base0D themed.theme.colors.emph_change;
    assert themed.theme.ribbons.add_border == themed.theme.ribbons.add;
    assert themed.theme.ribbons.delete_border == themed.theme.ribbons.delete;
    assert !(themed.theme.ribbons ? add_insertion);
    assert !(themed.theme.ribbons ? delete_insertion);
    assert themed.theme.minimap.change == colors.base0D;
    assert changed.theme.ribbons.add != themed.theme.ribbons.add;
    assert changed.theme.colors.bg == "#123456";
    assert changed.theme.colors.ok == "#654321";
    assert package.version == "0.3.0-unstable-2026-12-30";
    assert package.meta.mainProgram == "diffbandit";
    assert lib.meta.availableOn pkgs.stdenv.hostPlatform package;
    assert package.src.outputHash != "";
    assert package.tests.smoke.drvPath != "";
    assert package.drvPath != ""; true;
in
  lib.genAttrs ["aarch64-darwin" "x86_64-linux" "aarch64-linux"] check
