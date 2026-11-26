{
  inputs,
  stdenv,
  swift,
  ...
}: let
  upstream = inputs.leaf.packages.${stdenv.hostPlatform.system}.default;
in
  if stdenv.hostPlatform.isDarwin
  then
    upstream.overrideAttrs (old: {
      nativeBuildInputs = (old.nativeBuildInputs or []) ++ [swift];
      # Use Nix's Swift compiler and SDK, not an impure Xcode installation.
      postPatch =
        (old.postPatch or "")
        + ''
          substituteInPlace build.rs \
            --replace-fail 'Command::new("xcrun")' 'Command::new("swiftc")' \
            --replace-fail '.args(["swiftc", "-O",' '.args(["-O",'
        '';
      # Upstream otherwise silently embeds an empty browser helper on failure.
      CI = "1";
    })
  else upstream
