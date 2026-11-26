# Run with nix eval --impure --json --file packages/leaf/tests.nix
let
  flake = builtins.getFlake "git+file://${toString ../..}";
  check = system: let
    pkgs = flake.inputs.nixpkgs.legacyPackages.${system};
    upstream = flake.inputs.leaf.packages.${system}.default;
    leaf = pkgs.callPackage ./default.nix {inputs = flake.inputs;};
  in
    if pkgs.stdenv.hostPlatform.isDarwin
    then
      assert builtins.elem pkgs.swift leaf.nativeBuildInputs;
      assert leaf.CI == "1";
      assert builtins.match ".*substituteInPlace build.rs.*" leaf.postPatch != null; true
    else assert leaf.drvPath == upstream.drvPath; true;
in
  assert check "aarch64-darwin";
  assert check "aarch64-linux";
  assert check "x86_64-linux"; true
