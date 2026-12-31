# Evaluate the real Home Manager module without activating a desktop session.
let
  flake = builtins.getFlake ("git+file://" + toString ../../../..);
  pkgs = flake.nixosConfigurations.gamingrig.pkgs.extend (_: prev: {
    ns =
      prev.ns
      // {
        slimevr-openvr-driver = prev.callPackage ../../../../packages/slimevr-openvr-driver {};
      };
  });
  evaluate = enabled:
    flake.inputs.home-manager.lib.homeManagerConfiguration {
      inherit pkgs;
      extraSpecialArgs.inputs = flake.inputs;
      modules = [
        ../vr.nix
        ({lib, ...}: {
          options.ns.scripts.enable = lib.mkEnableOption "scripts";
          config = {
            home.username = "fixture";
            home.homeDirectory = "/home/fixture";
            home.stateVersion = "25.11";
            ns.gaming.vr.enable = enabled;
          };
        })
      ];
    };
  cfg = (evaluate true).config;
  units = cfg.systemd.user.services;
  session = builtins.fromJSON (builtins.unsafeDiscardStringContext cfg.xdg.configFile."vr-session/config.json".text);
in
  assert !(flake.inputs ? openvr-walkinplace);
  assert !(pkgs.ns ? openvr-walkinplace);
  assert !(pkgs.ns ? vr-session-probe);
  assert !(builtins.hasAttr "vr-game-alyx" (evaluate false).config.xdg.desktopEntries);
  assert cfg.ns.scripts.enable;
  assert cfg.xdg.desktopEntries.vr-game-alyx.name == "VR: Half-Life Alyx";
  assert builtins.match ".*vr-session launch alyx" cfg.xdg.desktopEntries.vr-game-alyx.exec != null;
  assert units."vr-game@".Unit.Requires == ["vr-session.target"];
  assert units."vr-game@".Unit.PartOf == ["vr-session.target"];
  assert builtins.elem "SLIMEVR_SOCKET_DIR=/home/fixture/.local/share/dev.slimevr.SlimeVR" units.vr-slimevr.Service.Environment;
  assert units.vr-slimevr.Service.ExecStart == ["${cfg.home.profileDirectory}/bin/vr-slimevr server"];
  assert units.vr-slimevr.Service.WorkingDirectory == "${cfg.ns.gaming.vr.slimevrServerPackage}/share/slimevr";
  assert builtins.match ".*vr-slimevr gui" cfg.xdg.desktopEntries.slimevr.exec != null;
  assert session.slimevrServer == "${cfg.ns.gaming.vr.slimevrServerPackage}/bin/slimevr-server";
  assert units.vr-slimevr.Service.Restart == "always";
  assert units.vr-slimevr.Service.Type == "exec";
  assert cfg.systemd.user.targets.vr-session.Unit.Wants == ["vr-slimevr.service"];
  assert cfg.systemd.user.targets.vr-session.Unit.After == ["vr-slimevr.service"];
  assert builtins.attrNames session == ["games" "slimevrGui" "slimevrServer" "steam"];
  assert units.vr-slimevr.Unit.StartLimitBurst == 3;
  assert !(units ? vr-walkinplace);
  assert !(cfg.ns.gaming.vr ? walkInPlacePackage);
  assert !(cfg.programs ? openvr-walkinplace);
  assert !(session ? walkInPlaceDriver);
  assert !(session ? walkInPlaceManifest);
  assert !(cfg.xdg.dataFile ? "OpenVRWalkInPlace/driver");
  assert !(units.vr-steam-client.Unit ? PartOf);
  assert !(units.vr-steam-client.Service ? Restart);
  assert !(cfg.xdg.configFile ? "dev.slimevr.SlimeVR/vrconfig.yml");
  assert !(units.vr-slimevr ? Install);
  assert cfg.systemd.user.targets.vr-session.Unit.Description != ""; true
