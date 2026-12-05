# Portable evaluation only: foreign-platform derivations are never built here.
{nixpkgs ? (builtins.getFlake ("git+file://" + toString ../../../..)).inputs.nixpkgs.outPath}: let
  pkgs = import nixpkgs {
    config = {};
    overlays = [];
  };
  inherit (pkgs) lib;
  retired = ["agent-work" "agent-coordinate" "agent-dispatch"];
  names = retired ++ ["workflow"];
  scripts = system: enabled: let
    real = import nixpkgs {
      inherit system;
      config = {};
      overlays = [];
    };
    configuration =
      (lib.evalModules {
        specialArgs.pkgs = real;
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
    builtins.filter (package: builtins.elem (lib.getName package) names) configuration.home.packages;
  platform = system: let
    allEnabled = scripts system true;
    engine = builtins.head allEnabled;
    expected = import nixpkgs {
      inherit system;
      config = {};
      overlays = [];
    };
  in
    assert lib.assertMsg (map lib.getName allEnabled == ["workflow"]) "workflow must be the sole installed orchestration command";
    assert builtins.all (dependency: builtins.elem (toString dependency) (map toString engine.runtimeInputs)) [expected.yq-go expected.git expected.go-task expected.bash expected.openssh];
    assert scripts system false == [] && scripts system null == []; true;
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
  assert builtins.all (name: lib.assertMsg (builtins.pathExists (filtered + "/${name}/SKILL.md") && builtins.pathExists (filtered + "/${name}/${name}.template.yaml")) "active skill missing from filtered layout: ${name}") (builtins.attrNames (lib.filterAttrs (_: skill: skill.mode != "retired") active));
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
