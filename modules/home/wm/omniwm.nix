{
  config,
  lib,
  pkgs,
  ...
}: let
  cfg = config.ns.wm.omniwm;
  bindings = import ./omniwm/bindings.nix;
  permissionCheck = pkgs.writeScriptBin "omniwm-permissions" (builtins.readFile ../scripts/omniwm-permissions);
  skhdConfig = pkgs.writeText "omniwm-skhdrc" (import ./omniwm/render-skhd.nix bindings);
in {
  options.ns.wm.omniwm.enable = lib.mkEnableOption "OmniWM with niri-style shortcuts (installed through Homebrew)";

  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = pkgs.stdenv.hostPlatform.isDarwin;
        message = "OmniWM requires macOS on Apple Silicon.";
      }
      {
        assertion = !config.ns.wm.rectangle.enable;
        message = "Disable Rectangle before enabling OmniWM to avoid conflicting window managers.";
      }
    ];

    # Disabling the Rectangle module alone would leave its old login preference.
    targets.darwin.defaults."com.knollsoft.Rectangle".launchOnLogin = false;
    home.packages = [pkgs.skhd permissionCheck];
    home.activation.omniwmPermissions = lib.hm.dag.entryAfter ["writeBoundary"] ''
      if [ -z "''${DRY_RUN_CMD:-}" ]; then
        ${pkgs.bash}/bin/bash ${permissionCheck}/bin/omniwm-permissions --notify ${pkgs.skhd}/bin/skhd || true
      fi
    '';
    xdg.configFile = {
      "omniwm/settings.luau" = {
        source = ./omniwm/settings.luau;
        # Replace OmniWM's generated file with the managed configuration.
        force = true;
      };
      "omniwm/skhdrc".source = skhdConfig;
      "omniwm/KEYBINDINGS.md".source = ./omniwm/README.md;
    };

    launchd.agents.omniwm-hotkeys = {
      enable = true;
      config = {
        ProgramArguments = ["${pkgs.skhd}/bin/skhd" "-c" "${skhdConfig}"];
        EnvironmentVariables = {
          PATH = "/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin";
          SHELL = "/bin/bash";
        };
        RunAtLoad = true;
        KeepAlive = true;
        ThrottleInterval = 10;
        StandardOutPath = "${config.home.homeDirectory}/Library/Logs/omniwm-hotkeys.log";
        StandardErrorPath = "${config.home.homeDirectory}/Library/Logs/omniwm-hotkeys.log";
      };
    };
  };
}
