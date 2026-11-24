{
  runner,
  enableKb,
}: {
  version = 1;
  # A custom spec replaces upstream defaults, so retain every built-in binding.
  spec =
    [
      {
        keys = "w";
        group = "Sessions";
        icon = "󰙅";
      }
      {
        keys = "wn";
        action = "session.new";
        desc = "New session";
        icon = "";
      }
      {
        keys = "ws";
        action = "session.switch";
        desc = "Switch session";
        icon = "󰒺";
      }
      {
        keys = "wh";
        action = "session.previous";
        desc = "Previous";
        icon = "";
      }
      {
        keys = "wl";
        action = "session.next";
        desc = "Next";
        icon = "";
      }
      {
        keys = "wr";
        action = "session.rename";
        desc = "Rename";
        icon = "󰏫";
      }
      {
        keys = "wx";
        action = "session.close";
        desc = "Close session";
        icon = "󰅖";
        confirm = true;
      }
      {
        keys = "t";
        group = "Tabs";
        icon = "";
      }
      {
        keys = "tn";
        action = "client.tab.new";
        desc = "New tab";
        icon = "";
      }
      {
        keys = "th";
        action = "client.tab.previous";
        desc = "Previous";
        icon = "";
      }
      {
        keys = "tl";
        action = "client.tab.next";
        desc = "Next";
        icon = "";
      }
      {
        keys = "tr";
        action = "client.tab.rename";
        desc = "Rename";
        icon = "󰏫";
      }
      {
        keys = "tx";
        action = "client.tab.close";
        desc = "Close tab";
        icon = "󰅖";
        confirm = true;
      }
      {
        keys = "v";
        action = "pane.split";
        desc = "Split right";
        icon = "";
        args.direction = "right";
      }
      {
        keys = "s";
        action = "pane.split";
        desc = "Split down";
        icon = "";
        args.direction = "down";
      }
      {
        keys = "x";
        action = "pane.close";
        desc = "Close pane";
        icon = "󰅖";
        confirm = true;
      }
      {
        keys = "e";
        action = "client.sidebar.toggle";
        desc = "Sidebar";
        icon = "󰙀";
      }
      {
        keys = "c";
        action = "client.palette.toggle";
        desc = "Command palette";
        icon = "";
      }
    ]
    ++ (
      if enableKb
      then [
        {
          keys = "k";
          group = "Knowledge Base";
        }
        {
          keys = "kc";
          desc = "Calendar";
          action = "script.run";
          args = {
            path = runner;
            args = ["kb-calendar"];
          };
        }
        {
          keys = "kd";
          desc = "Today's daily note";
          action = "script.run";
          args = {
            path = runner;
            args = ["kb-daily"];
          };
        }
        {
          keys = "kn";
          desc = "New note";
          action = "script.run";
          args = {
            path = runner;
            args = ["kb-note"];
          };
        }
        {
          keys = "ks";
          desc = "Notes session";
          action = "script.run";
          args = {
            path = runner;
            args = ["kb-session"];
          };
        }
      ]
      else []
    );
}
