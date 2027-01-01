{
  config,
  lib,
  ...
}: let
  cfg = config.ns.tools;
  colors = config.lib.stylix.colors.withHashtag;
  # Match upstream's background/accent blending and round each RGB channel.
  tint = percent: accent:
    "#"
    + lib.concatMapStrings (offset: let
      background = lib.fromHexString (builtins.substring offset 2 colors.base00);
      foreground = lib.fromHexString (builtins.substring offset 2 accent);
      channel = builtins.div (background * (100 - percent) + foreground * percent + 50) 100;
    in
      lib.toLower (lib.fixedWidthString 2 "0" (lib.toHexString channel))) [1 3 5];
  added = tint 22 colors.base0B;
  deleted = tint 22 colors.base08;
  changed = tint 22 colors.base0D;
  moved = tint 20 colors.base0E;
in {
  config = lib.mkIf cfg.enable {
    home.shellAliases.db = "diffbandit";

    # Share the Flair-backed Stylix palette used by Yazi and Ghostty.
    xdg.configFile."diffbandit/config.toml".text = ''
      [theme]
      name = "dark"

      [theme.colors]
      bg = "${colors.base00}"
      bg_alt = "${colors.base01}"
      bg_bar = "${colors.base00}"
      bg_selected = "${colors.base02}"
      border = "${colors.base03}"
      border_focused = "${colors.base0D}"
      fg = "${colors.base05}"
      fg_muted = "${colors.base04}"
      fg_dim = "${colors.base03}"
      accent = "${colors.base0D}"
      accent_alt = "${colors.base0E}"
      warn = "${colors.base0A}"
      error = "${colors.base08}"
      ok = "${colors.base0B}"
      emph_add = "${tint 40 colors.base0B}"
      emph_delete = "${tint 40 colors.base08}"
      emph_change = "${tint 40 colors.base0D}"
      move_bg = "${moved}"
      move_emph = "${tint 36 colors.base0E}"
      move_badge_fg = "${colors.base0E}"
      search_bg = "${colors.base02}"
      search_fg = "${colors.base0A}"
      search_cur_bg = "${colors.base0A}"
      search_cur_fg = "${colors.base00}"
      fold_bg = "${colors.base01}"
      fold_fg = "${colors.base04}"

      [theme.syntax]
      keyword = "${colors.base0E}"
      string = "${colors.base0B}"
      comment = "${colors.base03}"
      number = "${colors.base09}"
      type = "${colors.base0A}"
      function = "${colors.base0D}"
      macro = "${colors.base0C}"
      constant = "${colors.base09}"
      operator = "${colors.base05}"
      property = "${colors.base08}"
      lifetime = "${colors.base0F}"
      heading = "${colors.base0D}"

      [theme.ribbons]
      add = "${added}"
      add_border = "${added}"
      delete = "${deleted}"
      delete_border = "${deleted}"
      change = "${changed}"
      change_border = "${changed}"
      moved = "${moved}"
      moved_border = "${colors.base0E}"

      [theme.minimap]
      add = "${colors.base0B}"
      delete = "${colors.base08}"
      change = "${colors.base0D}"
      active_border = "${colors.base0D}"
      viewport_fill = "${colors.base01}"
      viewport_border = "${colors.base04}"
      cursor = "${colors.base05}"

      [theme.graph]
      head_core = "${colors.base05}"
      lanes = ["${colors.base0D}", "${colors.base0B}", "${colors.base0E}", "${colors.base0A}", "${colors.base0C}", "${colors.base09}", "${colors.base08}", "${colors.base0F}"]
    '';
  };
}
