--!strict
-- Personal overrides for OmniWM 0.9.5; unspecified settings use upstream defaults.
local settings: OmniWMSettings = {
    general = {
        defaultLayoutType = "niri",
        hotkeysEnabled = false, -- skhd owns the desktop shortcuts.
        ipcEnabled = true,
    },
    focus = {
        followsMouse = false,
        moveMouseToFocusedWindow = true,
        crossesMonitorAtEdge = false,
        followsWindowToMonitor = true,
    },
    gestures = { scrollEnabled = false },
    gaps = {
        size = 6,
        fullscreenUsesOuterGaps = true,
        outer = { left = 6, right = 6, top = 6, bottom = 6 },
    },
    niri = {
        visibleContainerCount = 3,
        containerPrimarySpanPresets = { 0.33333, 0.5, 0.66667 },
        defaultContainerPrimarySpan = 1,
        resizeStepPercent = 10,
        singleWindowFit = "container_primary_span",
    },
    borders = {
        enabled = true,
        width = 1,
        color = { red = 125 / 255, green = 174 / 255, blue = 163 / 255, alpha = 1 },
    },
    workspaceBar = {
        enabled = false,
        position = "overlappingMenuBar",
        notchMode = "fillLeftOfNotch",
        reserveLayoutSpace = false,
    },
    clipboard = { historyEnabled = true },
    quakeTerminal = { enabled = false },
    hiddenBar = { enabled = false },
    workspaces = {
        {
            id = "00000000-0000-4000-8000-000000000001",
            name = "1",
            layoutType = "niri",
            monitorAssignment = { type = "main" },
        },
    },
    appRules = {
        {
            id = "00000000-0000-4000-9000-000000000001",
            bundleId = "md.obsidian",
            initialContainerPrimarySpan = 1,
        },
        {
            id = "00000000-0000-4000-9000-000000000002",
            bundleId = "",
            titleRegex = "^(Picture-in-Picture|Picture in picture|Discord Popout|floating)$",
            layout = "float",
        },
        {
            id = "00000000-0000-4000-9000-000000000003",
            bundleId = "com.mitchellh.ghostty",
            minWidth = 90,
            minHeight = 48,
        },
    },
}
return settings
