let
  flake = builtins.getFlake (toString ../../../..);
  config = flake.homeConfigurations."deck@steamdeck".config;
  inherit (flake.inputs.nixpkgs) lib;
  names = map lib.getName config.home.packages;
in
  assert config.ns.gaming.enable;
  assert !config.programs.minecraft-servers.enable;
  assert builtins.all (name: !(builtins.elem name names)) ["prismlauncher" "packwiz" "glfw" "vulkan-loader"];
  assert builtins.all (name: !(lib.hasInfix "PrismLauncher" name)) (builtins.attrNames config.home.file);
  assert !(config.home.activation ? generateServersDat); true
