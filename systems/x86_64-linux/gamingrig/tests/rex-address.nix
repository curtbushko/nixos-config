let
  host = import ../default.nix {
    config = {};
    inputs = {};
    lib = {};
    pkgs = {};
  };
in
  assert host.ns.services.rex.lanAddress == "192.168.2.172";
  assert host.ns.services.rex.enable; true
