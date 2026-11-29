{pkgs}:
pkgs.runCommand "agent-resources" {} ''
  mkdir -p "$out"
  cp -R ${./.} "$out/agent-contracts"
  cp -R ${import ./skills-source.nix} "$out/skills"
''
