package ui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
    Name    string
    BG      lipgloss.Color
    Panel   lipgloss.Color
    Accent  lipgloss.Color
    Accent2 lipgloss.Color
    Text    lipgloss.Color
    Muted   lipgloss.Color
    CodeBG  lipgloss.Color
    Border  lipgloss.Color
    Figure  string
}

var themes = map[string]Theme{
    "neon": {
        Name:    "neon",
        BG:      "#0B1020",
        Panel:   "#121A31",
        Accent:  "#7C3AED",
        Accent2: "#22D3EE",
        Text:    "#E5F0FF",
        Muted:   "#91A3C0",
        CodeBG:  "#111827",
        Border:  "#2A365D",
        Figure:  "cyan",
    },
    "forest": {
        Name:    "forest",
        BG:      "#08140E",
        Panel:   "#102118",
        Accent:  "#4ADE80",
        Accent2: "#FACC15",
        Text:    "#F0FFF4",
        Muted:   "#B5D6C1",
        CodeBG:  "#0E1B14",
        Border:  "#244835",
        Figure:  "green",
    },
    "mono": {
        Name:    "mono",
        BG:      "#111111",
        Panel:   "#181818",
        Accent:  "#FAFAFA",
        Accent2: "#A3A3A3",
        Text:    "#F5F5F5",
        Muted:   "#A1A1AA",
        CodeBG:  "#151515",
        Border:  "#333333",
        Figure:  "white",
    },
}

func GetTheme(name string) Theme {
    if t, ok := themes[name]; ok {
        return t
    }
    return themes["neon"]
}
