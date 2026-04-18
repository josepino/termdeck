package main

import (
    "flag"
    "fmt"
    "os"
    "strings"

    tea "github.com/charmbracelet/bubbletea"

    "termdeck/internal/deck"
    "termdeck/internal/ui"
)

func main() {
    var themeName string
    flag.StringVar(&themeName, "theme", "neon", "Theme: neon | forest | mono")
    flag.Parse()

    if flag.NArg() == 0 {
        fmt.Println("usage: termdeck [-theme neon|forest|mono] deck.md")
        os.Exit(1)
    }

    path := flag.Arg(0)
    data, err := os.ReadFile(path)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error reading deck: %v\n", err)
        os.Exit(1)
    }

    slides := deck.ParseSlides(string(data))
    if len(slides) == 0 {
        fmt.Fprintln(os.Stderr, "no slides found")
        os.Exit(1)
    }

    title := strings.TrimSuffix(path, ".md")
    theme := ui.GetTheme(themeName)
    model := ui.NewModel(slides, theme, title)

    program := tea.NewProgram(model, tea.WithAltScreen())
    if _, err := program.Run(); err != nil {
        fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
        os.Exit(1)
    }
}
