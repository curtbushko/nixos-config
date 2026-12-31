{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.ns.gaming.vr;
  inherit (lib) mkOption types;
  bin = "${config.home.profileDirectory}/bin";
  dependencies = [pkgs.coreutils pkgs.jq pkgs.util-linux pkgs.systemd pkgs.libnotify];
  environment = [
    "PATH=${lib.makeBinPath dependencies}:${bin}:/run/current-system/sw/bin"
    "VR_SESSION_CONFIG=${config.xdg.configHome}/vr-session/config.json"
  ];
  helperUnit = {
    PartOf = ["vr-session.target"];
    After = ["graphical-session.target"];
    StartLimitIntervalSec = 120;
    StartLimitBurst = 3;
  };
  helperService = {
    Environment = environment;
    Type = "exec";
    Restart = "always";
    RestartSec = 5;
    TimeoutStopSec = 15;
    KillMode = "control-group";
  };
in {
  options.ns.gaming.vr = {
    enable = lib.mkEnableOption "ordered desktop VR startup";
    slimevrPackage = mkOption {
      type = types.package;
      default = pkgs.slimevr;
      description = "SlimeVR GUI and its bundled server launcher.";
    };
    slimevrServerPackage = mkOption {
      type = types.package;
      default = pkgs.slimevr-server;
      description = "SlimeVR backend, supervised independently of the GUI.";
    };
    driverPackage = mkOption {
      type = types.package;
      default = pkgs.ns.slimevr-openvr-driver;
      description = "Pinned SlimeVR OpenVR driver package.";
    };
    games = mkOption {
      type = types.attrsOf (types.submodule {
        options = {
          name = mkOption {type = types.str;};
          appId = mkOption {type = types.strMatching "[0-9]+";};
        };
      });
      default.alyx = {
        name = "Half-Life Alyx";
        appId = "546560";
      };
      description = "Steam games exposed as ordered-start desktop entries.";
    };
  };

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = pkgs.stdenv.hostPlatform.system == "x86_64-linux";
        message = "Managed VR sessions currently require x86_64-linux.";
      }
      {
        assertion = lib.all (name: builtins.match "[a-zA-Z0-9_-]+" name != null) (builtins.attrNames cfg.games);
        message = "VR game keys must contain only letters, digits, underscores, or hyphens.";
      }
    ];
    ns.scripts.enable = true;
    home.packages = [cfg.slimevrPackage cfg.driverPackage] ++ dependencies;
    xdg.configFile."vr-session/config.json".text = builtins.toJSON {
      inherit (cfg) games;
      steam = "/run/current-system/sw/bin/steam";
      slimevrServer = "${cfg.slimevrServerPackage}/bin/slimevr-server";
      slimevrGui = "${cfg.slimevrPackage}/bin/slimevr";
    };
    xdg.desktopEntries =
      lib.mapAttrs' (key: game:
        lib.nameValuePair "vr-game-${key}" {
          name = "VR: ${game.name}";
          exec = "${bin}/vr-session launch ${key}";
          icon = "steam";
          terminal = false;
          categories = ["Game"];
        })
      cfg.games
      // {
        slimevr = {
          name = "SlimeVR";
          comment = "Open tracking controls without owning the backend lifetime";
          exec = "${bin}/vr-slimevr gui";
          icon = "slimevr";
          terminal = false;
          categories = ["Utility"];
        };
        vr-session-stop = {
          name = "Stop VR Helpers";
          comment = "Stop session-managed SlimeVR; leave Steam and games running";
          exec = "${bin}/vr-session stop";
          icon = "process-stop";
          terminal = false;
          categories = ["Game"];
        };
      };
    systemd.user.targets.vr-session.Unit = {
      Description = "Explicit managed VR helper session";
      Wants = ["vr-slimevr.service"];
      After = ["vr-slimevr.service"];
    };
    systemd.user.services = {
      "vr-game@" = {
        Unit = {
          Description = "Ordered startup of Steam VR game %i";
          Requires = ["vr-session.target"];
          After = ["vr-session.target" "graphical-session.target"];
          PartOf = ["vr-session.target"];
        };
        Service = {
          Type = "oneshot";
          ExecStart = "${bin}/vr-session run %i";
          Environment = environment;
          TimeoutStartSec = 120;
          TimeoutStopSec = 5;
        };
      };
      vr-steam-client = {
        Unit.Description = "Start Steam for VR (not stopped with VR helpers)";
        Service = {
          ExecStart = "/run/current-system/sw/bin/steam -silent";
          Environment = environment;
        };
      };
      vr-slimevr = {
        Unit = helperUnit // {Description = "SlimeVR tracking backend for the VR session";};
        Service =
          helperService
          // {
            ExecStart = "${bin}/vr-slimevr server";
            WorkingDirectory = "${cfg.slimevrServerPackage}/share/slimevr";
            # Preserve the GUI launcher's heap limit and the container-visible socket path.
            Environment = environment ++ ["JAVA_TOOL_OPTIONS=-Xmx128M" "SLIMEVR_SOCKET_DIR=${config.xdg.dataHome}/dev.slimevr.SlimeVR"];
          };
      };
    };
  };
}
