{
  config,
  inputs,
  lib,
  pkgs,
  ...
}: let
  inherit (lib) mkIf mkOption types;
  cfg = config.ns.gaming;
in {
  imports = [
    inputs.minecraft-servers.homeManagerModules.default
  ];

  options.ns.gaming.minecraft.enable = mkOption {
    type = types.bool;
    default = true;
    description = "Whether to install Minecraft and Prism Launcher when gaming is enabled.";
  };

  config = mkIf (cfg.enable && cfg.minecraft.enable) {
    # Enable the minecraft-servers module for Prism Launcher setup
    programs.minecraft-servers = {
      enable = true;
      # Pre-configure servers in the multiplayer menu
      serverEntries = [
        {
          name = "D&J Server (gamingrig)";
          ip = "gamingrig:25565";
        }
        {
          name = "Homestead (gamingrig)";
          ip = "gamingrig:25566";
        }
      ];
    };

    home.packages = with pkgs; [
      vulkan-loader
      glfw
      packwiz
    ];
  };
}
