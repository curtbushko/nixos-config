# Portable evaluation only: foreign-platform derivations are never built here.
{nixpkgs ? (builtins.getFlake ("git+file://" + toString ../../../..)).inputs.nixpkgs.outPath}: let
  pkgs = import nixpkgs {};
  inherit (pkgs) lib;
  names = ["agent-work" "agent-coordinate" "agent-dispatch"];
  scripts = system: enabled: let
    real = import nixpkgs {inherit system;};
    observed = real // {writeShellApplication = args: (real.writeShellApplication args) // {testRuntimeInputs = args.runtimeInputs;};};
    configuration =
      (lib.evalModules {
        specialArgs.pkgs = observed;
        modules =
          [
            {
              options.home.packages = lib.mkOption {
                type = lib.types.listOf lib.types.package;
                default = [];
              };
            }
            ../../scripts/default.nix
          ]
          ++ lib.optional (enabled != null) {ns.scripts.enable = enabled;};
      }).config;
  in
    builtins.filter (package: builtins.elem package.name names) configuration.home.packages;
  platform = system: let
    enabled = scripts system true;
    runtimeNames = package: map lib.getName package.testRuntimeInputs;
    runtimePaths = package: map toString package.testRuntimeInputs;
    expected = import nixpkgs {inherit system;};
    linux = lib.hasSuffix "linux" system;
    dependencies = [expected.bash expected.git expected.jq expected.coreutils expected.go-task] ++ lib.optionals linux [expected.procps expected.util-linux];
  in
    assert lib.assertMsg (map (package: package.name) enabled == names) "ownership commands missing from enabled scripts";
    assert scripts system false == [] && scripts system null == [];
    assert builtins.all (package: builtins.all (dependency: builtins.elem (toString dependency) (runtimePaths package)) dependencies) enabled;
    assert linux || builtins.all (package: !lib.any (name: lib.hasPrefix "procps" name || lib.hasPrefix "util-linux" name) (runtimeNames package)) enabled; true;
  harness = path: prefix: enabled: let
    configuration =
      (lib.evalModules {
        specialArgs = {
          inherit pkgs;
          inputs = {};
          system = pkgs.stdenv.hostPlatform.system;
        };
        modules = [
          {
            options.home.file = lib.mkOption {
              type = lib.types.attrsOf lib.types.anything;
              default = {};
            };
            options.ns.llm.enable = lib.mkOption {
              type = lib.types.bool;
              default = false;
            };
            config = {
              _module.check = false;
              ns.llm.enable = enabled;
              home.homeDirectory = "/nonexistent-agent-packaging-test";
            };
          }
          path
        ];
      }).config;
  in
    if enabled
    then {
      skills = toString configuration.home.file."${prefix}/skills".source;
      contracts = toString configuration.home.file."${prefix}/agent-contracts".source;
    }
    else builtins.attrNames configuration.home.file;
  mappings = [
    (harness ../claude.nix ".claude" true)
    (harness ../codex.nix ".codex" true)
    (harness ../pi/default.nix ".pi/agent" true)
  ];
  resources = import ../agent-contracts/resources.nix {inherit pkgs;};
  filtered = import ../agent-contracts/skills-source.nix;
  active = builtins.fromJSON (builtins.readFile ../agent-contracts/skills.json);
in
  assert platform "aarch64-darwin" && platform "x86_64-linux";
  assert builtins.all (skill: skill.mode != "retired") (builtins.attrValues active);
  assert builtins.all (name: lib.assertMsg (builtins.pathExists (filtered + "/${name}/SKILL.md") && builtins.pathExists (filtered + "/${name}/workflow.template.json")) "active skill missing from filtered layout: ${name}") (builtins.attrNames (lib.filterAttrs (_: skill: skill.mode != "retired") active));
  assert builtins.all (mapping:
    mapping
    == {
      skills = "${resources}/skills";
      contracts = "${resources}/agent-contracts";
    })
  mappings;
  assert harness ../claude.nix ".claude" false == [];
  assert harness ../codex.nix ".codex" false == [];
  assert harness ../pi/default.nix ".pi/agent" false == []; {
    passed = true;
    platforms = ["aarch64-darwin" "x86_64-linux"];
    inherit mappings;
  }
