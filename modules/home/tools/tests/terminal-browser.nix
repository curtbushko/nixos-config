# Run with nix eval --impure --json --file modules/home/tools/tests/terminal-browser.nix
let
  root = ../../../..;
  flake = builtins.getFlake "git+file://${toString root}";
  inherit (flake.inputs.nixpkgs) lib;
  systems = ["x86_64-linux" "aarch64-linux" "aarch64-darwin"];
  homes = lib.concatMap (system:
    map (home: let
      config = import (root + "/homes/${system}/${home}/default.nix") {
        inherit lib;
        pkgs = flake.inputs.nixpkgs.legacyPackages.${system};
        inputs = flake.inputs;
      };
    in
      assert (config.ns.tools.terminal-browser.enable or false)
      == (system == "aarch64-darwin" || home == "curtbushko@gamingrig"); "${system}/${home}")
    (builtins.attrNames (lib.filterAttrs (_: type: type == "directory") (builtins.readDir (root + "/homes/${system}")))))
  (builtins.filter (system: builtins.pathExists (root + "/homes/${system}")) systems);
  check = system: let
    pkgs = flake.inputs.nixpkgs.legacyPackages.${system}.extend (_: prev: {
      ns = {
        diffbandit = prev.callPackage ../../../../packages/diffbandit {};
        leaf = prev.callPackage (root + "/packages/leaf") {inputs = flake.inputs;};
        terminal-browser = prev.callPackage (root + "/packages/terminal-browser") {};
      };
    });
    tools = {config, ...}:
      builtins.removeAttrs (import ../default.nix {
        inherit config lib pkgs;
        inputs = flake.inputs;
      }) ["imports"];
    evaluate = settings:
      (lib.evalModules {
        modules = [
          tools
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
            options.programs.worktrunk.package = lib.mkOption {type = lib.types.package;};
            config.ns.tools = settings;
          }
        ];
      }).config;
    package = pkgs.ns.terminal-browser;
    enabled = evaluate {
      enable = true;
      terminal-browser.enable = true;
    };
    disabled = evaluate {enable = true;};
    extensionCommands =
      builtins.filter (line: lib.hasInfix "extensions " line)
      (lib.splitString "\n" (enabled.home.activation.terminalBrowserDarkReader.data + enabled.home.activation.terminalBrowserExtensions.data));
    off = evaluate {
      enable = false;
      terminal-browser.enable = true;
    };
  in
    assert builtins.elem package enabled.home.packages;
    assert enabled.home.shellAliases.tb == "terminal-browser";
    assert !(builtins.elem package disabled.home.packages);
    assert !(disabled.home.shellAliases ? tb);
    assert off.home.packages == [];
    assert !(off.home.shellAliases ? tb);
    assert lib.hasInfix "--replace-fail '_iNote \"Activating %s\" \"terminalBrowserDarkReader\"' ':'" enabled.home.extraBuilderCommands;
    assert lib.hasInfix "--replace-fail '_iNote \"Activating %s\" \"terminalBrowserExtensions\"' ':'" enabled.home.extraBuilderCommands;
    assert disabled.home.extraBuilderCommands == "";
    assert off.home.extraBuilderCommands == "";
    assert builtins.length extensionCommands == 5;
    assert builtins.all (line: lib.hasSuffix ">/dev/null 2>&1" line) extensionCommands;
    assert builtins.all (line: !(lib.hasInfix "|| true" line)) extensionCommands;
    assert lib.hasInfix "extensions load" enabled.home.activation.terminalBrowserDarkReader.data;
    assert lib.hasInfix (builtins.unsafeDiscardStringContext (toString package.darkreader)) enabled.home.activation.terminalBrowserDarkReader.data;
    assert builtins.attrNames package.extensions == ["bitwarden" "onepassword" "raindrop" "ublock-origin"];
    assert builtins.all (name:
      lib.hasInfix (builtins.unsafeDiscardStringContext (toString package.extensions.${name}))
      enabled.home.activation.terminalBrowserExtensions.data)
    (builtins.attrNames package.extensions);
    assert lib.hasInfix "extensions install" enabled.home.activation.terminalBrowserExtensions.data;
    assert lib.hasInfix "extensions load" enabled.home.activation.terminalBrowserExtensions.data;
    assert !(disabled.home.activation ? terminalBrowserExtensions);
    assert !(off.home.activation ? terminalBrowserExtensions);
    assert !(disabled.home.activation ? terminalBrowserDarkReader);
    assert !(off.home.activation ? terminalBrowserDarkReader);
    assert !(package ? postPatch);
    assert package.tests.darkreader.drvPath != "";
    assert lib.meta.availableOn pkgs.stdenv.hostPlatform package;
    assert package.meta.mainProgram == "terminal-browser";
    assert package.src.outputHash != "";
    assert package.drvPath != ""; true;
in
  assert builtins.length homes > 0;
  assert builtins.deepSeq homes true;
    lib.genAttrs systems check
