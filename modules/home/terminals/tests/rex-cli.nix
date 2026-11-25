# Evaluate the CLI consumers without building a host configuration.
let
  appPath = "/Applications/Rex.app";
  expected = "${appPath}/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex";
  mkModule = mkModuleWithTools true;
  mkModuleWithTools = toolsEnabled: isDarwin: lanEnabled: listenAddress:
    import ../rex.nix {
      config = {
        ns.terminals = {
          enable = true;
          rex = {
            inherit appPath;
            enable = true;
            lan = {
              enable = lanEnabled;
              inherit listenAddress;
            };
          };
        };
        ns.scripts.enable = true;
        ns.tools.enable = toolsEnabled;
        programs.rex-whichkey.package = "/test/whichkey";
        home.profileDirectory = "/test/profile";
        home.homeDirectory = "/test/home";
        xdg.configHome = "/test/config";
        xdg.stateHome = "/test/state";
        xdg.configFile."ghostty/config".text = "";
        lib.file.mkOutOfStoreSymlink = path: path;
      };
      inputs = {
        rex-whichkey.homeManagerModules.default = {};
        leaf = {
          outPath = "/test/leaf-source";
          packages.test-system.default = "/test/leaf-package";
        };
      };
      lib = {
        mkIf = condition: value:
          if condition
          then value
          else {};
        mkOption = value: value;
        optionalString = condition: value:
          if condition
          then value
          else "";
        mkMerge = builtins.foldl' (acc: next: acc // next) {};
        hm.dag.entryAfter = _: script: script;
        types = {
          str = null;
          bool = null;
        };
        concatStringsSep = builtins.concatStringsSep;
        splitString = _: _: [];
        hasPrefix = _: _: false;
        escapeShellArg = builtins.toJSON;
        makeBinPath = _: "/test/bin";
      };
      pkgs = {
        stdenv.hostPlatform = {
          inherit isDarwin;
          system = "test-system";
        };
        writeText = _: _: "/test/theme";
        writeShellScript = name: _: "/nix/store/test-${name}";
        jq = "/test/jq";
        coreutils = "/test/coreutils";
        diffutils = "/test/diffutils";
        bash = "/test/bash";
      };
    };
  module = mkModule true true "0.0.0.0:7297";
  localOnly = mkModule true false "0.0.0.0:7297";
  withoutTools = mkModuleWithTools false true false "0.0.0.0:7297";
  custom = mkModule true true "192.0.2.1:8000";
  linux = mkModule false false "0.0.0.0:7297";
  workHome = import (../../../../homes/aarch64-darwin + "/curtbushko@curtbushko-K4W6XK6XND/default.nix") {
    pkgs = {};
    inputs = {};
    lib.mkForce = value: value;
  };
  contains = needle: text: builtins.replaceStrings [needle] [""] text != text;
  menu = builtins.fromJSON (builtins.unsafeDiscardStringContext module.config.xdg.configFile."rex-whichkey/config.json".text);
  scripts = builtins.filter (entry: (entry.action or "") == "script.run") menu.spec;
  withoutKb = import ../rex/whichkey-menu.nix {
    runner = "/test/runner";
    enableKb = false;
  };
in
  assert module.config.targets.darwin.defaults."com.superlogical.rex"."Workspace.terminalFontName" == "JetBrainsMono Nerd Font";
  assert module.config.targets.darwin.defaults."com.superlogical.rex"."Workspace.terminalFontStyle" == "Medium";
  assert module.config.targets.darwin.defaults."com.superlogical.rex"."Workspace.terminalFontPointSize" == 12.0;
  assert workHome.targets.darwin.defaults."com.superlogical.rex"."Workspace.terminalFontPointSize" == 13.0;
  assert module.config.targets.darwin.defaults."com.superlogical.rex"."Workspace.inactivePaneFadeMode" == "none";
  assert !module.config.targets.darwin.defaults."com.superlogical.rex"."Workspace.usesStandardInactiveWindowPaneStyles";
  assert module.config.targets.darwin.defaults."com.superlogical.rex".NSUserKeyEquivalents."Hide Rex Beta" == "@$^h";
  assert module.config.targets.darwin.defaults."com.superlogical.rex".NSUserKeyEquivalents."Hide Rex" == "@$^h";
  assert !module.config.targets.darwin.defaults."com.superlogical.rex"."rex.server.tailnet-enabled";
  assert !module.config.targets.darwin.defaults."com.superlogical.rex"."rex.server.automatic-restart-enabled";
  assert module.options.ns.terminals.rex.appPath.default == appPath;
  assert module.options.ns.terminals.rex.lan.enable.default == false;
  assert module.config.launchd.agents.rex-server.config.ProgramArguments
  == [
    expected
    "server"
    "run"
    "--extra-listen"
    "0.0.0.0:7297"
    "--allow-anonymous"
  ];
  assert module.config.launchd.agents.rex-server.config.RunAtLoad;
  assert module.config.launchd.agents.rex-server.config.KeepAlive;
  assert localOnly.config.launchd.agents.rex-server == {};
  assert localOnly.config.targets.darwin.defaults."com.superlogical.rex"."rex.server.automatic-restart-enabled";
  assert builtins.elem "192.0.2.1:8000" custom.config.launchd.agents.rex-server.config.ProgramArguments;
  assert module.config.home.file.".local/bin/rex".source == expected;
  assert module.config.programs.rex-whichkey.enable;
  assert contains ''dofile("/test/leaf-source/lua/leaf/init.lua").setup({'' module.config.xdg.configFile."rex/init.lua".text;
  assert contains ''bin = { "/test/leaf-package/bin/leaf" }'' module.config.xdg.configFile."rex/init.lua".text;
  assert contains "/test/profile/bin" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "-- >>> leaf >>>" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "/test/leaf-source" withoutTools.config.xdg.configFile."rex/init.lua".text;
  assert contains "whichkey.launch(ctx" withoutTools.config.xdg.configFile."rex/init.lua".text;
  assert !(module.options.ns.terminals.rex ? whichkeyHelper);
  assert contains ''development_directory = "/test/whichkey/bin"'' module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "@rex-whichkey-bin@" module.config.xdg.configFile."rex/init.lua".text;
  assert contains ''"/test/whichkey/bin/rex"'' module.config.xdg.configFile."rex/init.lua".text;
  assert !contains ''cli = "rex"'' module.config.xdg.configFile."rex/init.lua".text;
  assert contains "whichkey.launch(ctx" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "rex_whichkey.defaults" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "register_completion" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "rex_bin_dir" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains expected module.config.xdg.configFile."rex/init.lua".text;
  assert builtins.attrNames module.config.xdg.configFile == ["rex-whichkey/config.json" "rex/cycle.lua" "rex/init.lua"];
  assert menu.version == 1;
  assert builtins.map (entry: entry.keys) scripts == ["kc" "kd" "kn" "ks"];
  assert builtins.map (entry: entry.args.args) scripts == [["kb-calendar"] ["kb-daily"] ["kb-note"] ["kb-session"]];
  assert builtins.length menu.spec == 23;
  assert builtins.all (entry: builtins.substring 0 11 entry.args.path == "/nix/store/") scripts;
  assert builtins.length withoutKb.spec == 18;
  assert builtins.all (entry: (entry.action or "") != "script.run") withoutKb.spec;
  assert !contains "/tmp/" module.config.xdg.configFile."rex-whichkey/config.json".text;
  assert contains ''config = config_home .. "/rex-whichkey/config.json"'' module.config.xdg.configFile."rex/init.lua".text;
  assert module.config.xdg.configFile."rex/cycle.lua".source == ../rex/cycle.lua;
  assert linux.config.xdg.configFile."rex/cycle.lua".source == ../rex/cycle.lua;
  assert contains "rex.exec.start" module.config.xdg.configFile."rex/init.lua".text;
  assert !contains "checked(rex.exec(" module.config.xdg.configFile."rex/init.lua".text;
  assert contains "cycle_focus" module.config.xdg.configFile."rex/init.lua".text;
  assert linux.config.xdg.configFile."rex/init.lua".text == module.config.xdg.configFile."rex/init.lua".text;
  assert builtins.attrNames linux.config.xdg.configFile == ["rex-whichkey/config.json" "rex/cycle.lua" "rex/init.lua"];
  assert !(linux.config ? targets);
  assert !(linux.config ? launchd);
  assert contains (builtins.toJSON expected) module.config.home.activation.rexConfigReload; true
