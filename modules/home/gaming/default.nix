{lib, ...}: let
  inherit (lib) types mkOption;
in {
  options.ns.gaming = {
    enable = mkOption {
      type = types.bool;
      default = false;
      description = ''
        Whether to enable gaming
      '';
    };
  };

  imports = [
    ./minecraft.nix
    ./vr.nix
  ];
}
